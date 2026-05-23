package controller

import (
	"encoding/json"
	"net/http"

	"github.com/rasyidridha547/weather-notification-simple-project/internal/business"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/logger"
)

type WeatherController struct {
	Service *business.WeatherService
}

func (c *WeatherController) TriggerWeatherCheck(w http.ResponseWriter, r *http.Request) {
	resp, err := c.Service.ProcessWeatherReport()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Failed to process weather report: " + err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Weather report sent!",
		"data":    resp,
	})
}

func (c *WeatherController) WeatherCheck() {
	resp, err := c.Service.ProcessWeatherReport()
	if err != nil {
		logger.Error("Failed to process weather report: " + err.Error())
		return
	}

	jsonData, _ := json.Marshal(resp)
	logger.LogJSON("Weather report sent!", "weather_report", jsonData)
}

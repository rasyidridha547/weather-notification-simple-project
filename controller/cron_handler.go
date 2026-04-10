package controller

import (
	"encoding/json"
	"net/http"

	"github.com/rasyidridha547/weather-discord-simple-project/internal/business"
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
		"message": "Weather report sent to Discord!",
		"data":    resp,
	})
}

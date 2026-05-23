package controller

import (
	"encoding/json"
	"net/http"

	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/logger"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	logger.Info("Health Check OK!")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "OK",
	})
}

package controller

import (
	"encoding/json"
	"net/http"

	logger "github.com/rs/zerolog/log"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	logger.Info().Msg("Health Check OK!")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "OK",
	})
}

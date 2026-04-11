package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rasyidridha547/weather-discord-simple-project/config"
	"github.com/rasyidridha547/weather-discord-simple-project/controller"
	"github.com/rasyidridha547/weather-discord-simple-project/internal/business"
	"github.com/rasyidridha547/weather-discord-simple-project/internal/pkg/discord"
	"github.com/rasyidridha547/weather-discord-simple-project/internal/pkg/logger"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		logger.Info("No .env files")
	}
}

func main() {
	logger.InitGlobalLogger(true)

	// Setup
	discordConfig, _ := config.LoadDiscordConfig()

	discordClient, err := discord.NewClient(discordConfig.DiscordToken)
	if err != nil {
		logger.Error("Failed to create discord client: " + err.Error())
	}

	weatherService := &business.WeatherService{
		DiscordClient: discordClient,
		ChannelID:     discordConfig.ChannelID,
		TargetUserID:  discordConfig.TargetUserID,
	}

	weatherCtrl := &controller.WeatherController{
		Service: weatherService,
	}

	port := os.Getenv("PORT")
	if port == "" {
		logger.Info("PORT is not set, using default port 8080")
		port = "8080"
	}

	// HTTP Route
	mux := http.NewServeMux()
	mux.HandleFunc("/trigger", weatherCtrl.TriggerWeatherCheck)
	mux.HandleFunc("/health", controller.HealthCheck)

	go func() {
		weatherCtrl.TriggerWeatherCheck(nil, nil)
	}()

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		logger.Info("Server running on :" + port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen: " + err.Error())
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := discordClient.Close(); err != nil {
		logger.Error("Discord client close error:" + err.Error())
	}

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server Shutdown:" + err.Error())
	}

	logger.Info("Server exiting")
}

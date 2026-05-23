package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rasyidridha547/weather-notification-simple-project/config"
	"github.com/rasyidridha547/weather-notification-simple-project/controller"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/business"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/discord"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/logger"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/telegram"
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
	var discordClient *discord.Client
	var discordConfig *config.DiscordConfig
	var telegramClient *telegram.Client
	var telegramConfig *config.TelegramConfig

	switch {
	case os.Getenv("DISCORD_ENABLED") == "true":
		logger.Info("Discord integration is enabled")
		var err error
		discordConfig, err = config.LoadDiscordConfig()
		if err != nil {
			logger.Error("Failed to load discord config: " + err.Error())
		}
		discordClient, err = discord.NewClient(discordConfig.DiscordToken)
		if err != nil {
			logger.Error("Failed to create discord client: " + err.Error())
		}
	case os.Getenv("TELEGRAM_ENABLED") == "true":
		logger.Info("Telegram integration is enabled")
		var err error
		telegramConfig, err = config.LoadTelegramConfig()
		if err != nil {
			logger.Error("Failed to load telegram config: " + err.Error())
		}
		telegramClient, err = telegram.NewClient(telegramConfig.TelegramToken)
		if err != nil {
			logger.Error("Failed to create telegram client: " + err.Error())
		}
	default:
		logger.Info("Discord and Telegram integration is disabled")
	}

	var channelID, targetUserID string
	if discordConfig != nil {
		channelID = discordConfig.ChannelID
		targetUserID = discordConfig.TargetUserID
	} else if telegramConfig != nil {
		channelID = telegramConfig.TelegramChatID
	}

	weatherService := &business.WeatherService{
		TelegramClient:   telegramClient,
		DiscordClient:    discordClient,
		DiscordChannelID: channelID,
		TelegramChatID:   channelID,
		TargetUserID:     targetUserID,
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
		weatherCtrl.WeatherCheck()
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

	switch {
	case discordClient != nil:
		if err := discordClient.Close(); err != nil {
			logger.Error("Discord client close error:" + err.Error())
		}
	case telegramClient != nil:
		if err := telegramClient.Close(); err != nil {
			logger.Error("Telegram client close error:" + err.Error())
		}
	}

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server Shutdown:" + err.Error())
	}

	logger.Info("Server exiting")
}

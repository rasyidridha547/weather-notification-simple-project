package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rasyidridha547/weather-discord-simple-project/controller"
	"github.com/rasyidridha547/weather-discord-simple-project/internal/business"
	"github.com/rasyidridha547/weather-discord-simple-project/internal/pkg/discord"
)

func setupEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env files")
	}
}

func main() {
	setupEnv()
	// Setup
	discordClient, err := discord.NewClient(os.Getenv("DISCORD_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	weatherService := &business.WeatherService{
		DiscordClient: discordClient,
		ChannelID:     os.Getenv("CHANNEL_ID"),
		TargetUserID:  os.Getenv("TARGET_USER_ID"),
	}

	controller := &controller.WeatherController{
		Service: weatherService,
	}

	port := os.Getenv("PORT")
	if port == "" {
		log.Println("PORT is not set, using default port 8080")
		port = "8080"
	}

	// HTTP Route
	mux := http.NewServeMux()
	mux.HandleFunc("/trigger", controller.TriggerWeatherCheck)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		log.Println("Server running on :" + port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := discordClient.Close(); err != nil {
		log.Println("Discord client close error:", err)
	}

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
	log.Println("Server exiting")
}

package business

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/rasyidridha547/weather-notification-simple-project/internal/model"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/discord"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/logger"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/telegram"
)

type WeatherService struct {
	TelegramClient   *telegram.Client
	DiscordClient    *discord.Client
	DiscordChannelID string
	TelegramChatID   string
	TargetUserID     string
}

func getWeatherbyAPI(location string) (*http.Response, error) {
	url := fmt.Sprintf("https://api.bmkg.go.id/publik/prakiraan-cuaca?adm4=%s", location)

	resp, err := http.Get(url)
	if err != nil {
		logger.Error("Failed to fetch weather data: " + err.Error())
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		err := logger.Error("API request failed with status: " + resp.Status)
		return nil, err
	}

	return resp, nil
}

func decodeBMKGResponse(resp *http.Response) (*model.BMKGResponse, error) {
	var bmkgResp model.BMKGResponse
	if err := json.NewDecoder(resp.Body).Decode(&bmkgResp); err != nil {
		err := logger.Error("Failed to decode weather data: " + err.Error())
		return nil, err
	}
	defer resp.Body.Close()

	return &bmkgResp, nil
}

func (s *WeatherService) iterateWeatherForecast(bmkgResp *model.BMKGResponse) []string {
	var messages []string
	// Iterate only over the first group of weather forecasts (bmkgResp.Data[0].Cuaca[0])
	for _, cuaca := range bmkgResp.Data[0].Cuaca[0] {
		// Format the message
		message := fmt.Sprintf("<@%s>\n 📍 **%s**\n⏰ %s\n☁️ Status: %s\n Tutup Awan: %d%% \n\n Powered by BMKG Open Data",
			s.TargetUserID, bmkgResp.Lokasi.Desa, cuaca.DateTime, cuaca.WeatherDesc, cuaca.TutupAwan)
		messages = append(messages, message)
	}
	return messages
}

func (s *WeatherService) sendMessageToDiscord(bmkgResp *model.BMKGResponse) error {
	if s.DiscordClient == nil {
		logger.Info("Discord integration is not enabled, skipping message dispatch.")
		return nil
	}
	messages := s.iterateWeatherForecast(bmkgResp)
	for _, msg := range messages {
		err := s.DiscordClient.SendToDiscordBot(s.DiscordChannelID, msg)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *WeatherService) sendMessageToTelegram(bmkgResp *model.BMKGResponse) error {
	if s.TelegramClient == nil {
		logger.Info("Telegram integration is not enabled, skipping message dispatch.")
		return nil
	}
	messages := s.iterateWeatherForecast(bmkgResp)
	for _, msg := range messages {
		err := s.TelegramClient.SendToTelegramBot(s.TelegramChatID, msg)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *WeatherService) ProcessWeatherReport() (*model.BMKGResponse, error) {
	// get location from administrasi tingkat IV
	administrasiIV := os.Getenv("LOCATION")
	logger.Info("Fetching weather data for location: " + administrasiIV)
	resp, err := getWeatherbyAPI(administrasiIV)
	if err != nil {
		logger.Error("Failed to fetch weather data: " + err.Error())
		return nil, err
	}

	bmkgResp, err := decodeBMKGResponse(resp)
	if err != nil {
		logger.Error("Failed to decode weather data: " + err.Error())
		return nil, err
	}

	jsonData, _ := json.Marshal(bmkgResp)
	logger.LogJSON("Weather data fetched successfully", "weather_data", jsonData)

	if len(bmkgResp.Data) == 0 || len(bmkgResp.Data[0].Cuaca) == 0 {
		err := logger.Error("API response is empty")
		return nil, err
	}

	// locationName := bmkgResp.Lokasi.Desa

	if len(bmkgResp.Data[0].Cuaca) == 0 {
		err := logger.Error("weather data is empty")
		return nil, err
	}

	err = s.sendMessageToTelegram(bmkgResp)
	if err != nil {
		logger.Error("Failed to send message to Telegram: " + err.Error())
		return nil, err
	}

	err = s.sendMessageToDiscord(bmkgResp)
	if err != nil {
		logger.Error("Failed to send message to Discord: " + err.Error())
		return nil, err
	}

	return bmkgResp, nil
}

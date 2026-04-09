package business

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/rasyidridha547/weather-discord-simple-project/internal/model"
	"github.com/rasyidridha547/weather-discord-simple-project/internal/pkg/discord"
)

type WeatherService struct {
	DiscordClient *discord.Client
	ChannelID     string
	TargetUserID  string
}

func (s *WeatherService) ProcessWeatherReport() error {
	// get location from administrasi tingkat IV
	administrasiIV := os.Getenv("LOCATION")
	url := fmt.Sprintf("https://api.bmkg.go.id/publik/prakiraan-cuaca?adm4=%s", administrasiIV)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API request failed with status: %s", resp.Status)
	}

	var bmkgResp model.BMKGResponse
	if err := json.NewDecoder(resp.Body).Decode(&bmkgResp); err != nil {
		return err
	}

	if len(bmkgResp.Data) == 0 || len(bmkgResp.Data[0].Cuaca) == 0 {
		return fmt.Errorf("API response is empty")
	}

	latest := bmkgResp.Data[0].Cuaca[0][0]
	locationName := bmkgResp.Lokasi.Desa

	// Format the message
	message := fmt.Sprintf("<@%s> 📍 **%s**\n⏰ %s\n☁️ Status: %s",
		s.TargetUserID, locationName, latest.DateTime, latest.WeatherDesc)

	return s.DiscordClient.SendToDiscordBot(s.ChannelID, message)
}

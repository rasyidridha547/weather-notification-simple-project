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

	locationName := bmkgResp.Lokasi.Desa

	if len(bmkgResp.Data[0].Cuaca) == 0 {
		return fmt.Errorf("weather data is empty")
	}

	// Iterate only over the first group of weather forecasts (bmkgResp.Data[0].Cuaca[0])
	for _, cuaca := range bmkgResp.Data[0].Cuaca[0] {
		// Format the message
		message := fmt.Sprintf("<@%s>\n 📍 **%s**\n⏰ %s\n☁️ Status: %s\n Tutup Awan: %d%% \n\n Powered by BMKG Open Data",
			s.TargetUserID, locationName, cuaca.DateTime, cuaca.WeatherDesc, cuaca.TutupAwan)
		s.DiscordClient.SendToDiscordBot(s.ChannelID, message)
	}

	return nil
}

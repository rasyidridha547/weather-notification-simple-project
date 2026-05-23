package business

import (
	"reflect"
	"testing"

	"github.com/rasyidridha547/weather-notification-simple-project/internal/model"
)

func TestWeatherService_iterateWeatherForecast(t *testing.T) {
	type args struct {
		bmkgResp *model.BMKGResponse
	}
	tests := []struct {
		name string
		s    *WeatherService
		args args
		want []string
	}{
		{
			name: "Success Generate Messages",
			s: &WeatherService{
				TargetUserID: "12345",
			},
			args: args{
				bmkgResp: &model.BMKGResponse{
					Lokasi: model.Location{
						Desa: "Cimahi",
					},
					Data: []model.WeatherData{
						{
							Cuaca: [][]model.WeatherDetail{
								{
									{
										DateTime:    "2023-01-01 12:00:00",
										WeatherDesc: "Cerah",
										TutupAwan:   10,
									},
									{
										DateTime:    "2023-01-01 15:00:00",
										WeatherDesc: "Berawan",
										TutupAwan:   50,
									},
								},
							},
						},
					},
				},
			},
			want: []string{
				"<@12345>\n 📍 **Cimahi**\n⏰ 2023-01-01 12:00:00\n☁️ Status: Cerah\n Tutup Awan: 10% \n\n Powered by BMKG Open Data",
				"<@12345>\n 📍 **Cimahi**\n⏰ 2023-01-01 15:00:00\n☁️ Status: Berawan\n Tutup Awan: 50% \n\n Powered by BMKG Open Data",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.iterateWeatherForecast(tt.args.bmkgResp); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WeatherService.iterateWeatherForecast() = \n%v\nwant \n%v", got, tt.want)
			}
		})
	}
}

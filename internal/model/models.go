package model

type BMKGResponse struct {
	Lokasi Location      `json:"lokasi"`
	Data   []WeatherData `json:"data"`
}

type Location struct {
	Desa      string `json:"desa"`
	Kecamatan string `json:"kecamatan"`
}

type WeatherData struct {
	Cuaca [][]WeatherDetail `json:"cuaca"`
}

type WeatherDetail struct {
	DateTime    string `json:"local_datetime"`
	WeatherDesc string `json:"weather_desc"`
	TutupAwan   int    `json:"tcc"`
}

type DiscordPayload struct {
	Content string `json:"content"`
}

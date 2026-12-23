package weather

import (
	"time"
)

type apiError struct {
	Error  bool   `json:"error"`
	Reason string `json:"reason"`
}

type apiResponse struct {
	Current apiCurrent `json:"current"`
}

type apiCurrent struct {
	UpdatedAt   string  `json:"time"`
	Temperature float64 `json:"temperature_2m"`
	FeelsLike   float64 `json:"apparent_temperature"`
	WeatherCode int     `json:"weather_code"`
	IsDay       int     `json:"is_day"`
}

type Weather struct {
	UpdatedAt   time.Time `json:"updated_at"`
	Temperature float64   `json:"temperature"`
	FeelsLike   float64   `json:"feels_like"`
	WeatherCode int       `json:"weather_code"`
	IsDay       bool      `json:"is_day"`
}

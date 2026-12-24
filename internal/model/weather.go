package model

import "strings"

const (
	// WeatherCity is the city shown when none is saved.
	WeatherCity     = "101010100"
	WeatherCityName = "北京市"
)

// Weather is the weather tool's saved settings. City is the API's city id
// and Name is how that city is shown.
type Weather struct {
	APIKey string
	City   string
	Name   string
}

// ApplyDefaults replaces a missing city. A blank API key is kept blank.
func (w *Weather) ApplyDefaults() {
	if strings.TrimSpace(w.City) == "" || strings.TrimSpace(w.Name) == "" {
		w.City = WeatherCity
		w.Name = WeatherCityName
	}
}

// UseWeather stores saved weather settings and fills whatever was left blank.
func (a *App) UseWeather(saved Weather) {
	a.Weather = saved
	a.Weather.ApplyDefaults()
}

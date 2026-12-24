package model

import "testing"

func TestWeatherDefaults(t *testing.T) {
	a := New()
	if a.Weather != (Weather{City: WeatherCity, Name: WeatherCityName}) {
		t.Fatalf("%+v", a.Weather)
	}

	a.UseWeather(Weather{APIKey: "k", City: "101071201"})
	if a.Weather != (Weather{APIKey: "k", City: WeatherCity, Name: WeatherCityName}) {
		t.Fatalf("half a city %+v", a.Weather)
	}

	saved := Weather{APIKey: "k", City: "101071201", Name: "辽宁省 · 朝阳市"}
	a.UseWeather(saved)
	if a.Weather != saved {
		t.Fatalf("%+v", a.Weather)
	}

	if tool, ok := Lookup(ToolWeather); !ok || tool.Name != "天气" {
		t.Fatalf("%+v %v", tool, ok)
	}
}

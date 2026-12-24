package ui

import (
	"embed"
	"strings"
	"sync"

	"devbox/internal/tools/weather"

	myui "github.com/egoist/mygo/ui"
)

// The icons are the fill style of Meteocons (https://meteocons.com), from
// @meteocons/svg-static 0.1.0, MIT licensed. The files are unchanged; the
// license beside them ships in the program too.
//
//go:embed icons/weather
var weatherIconFiles embed.FS

// The set draws on a wide margin, which iconViewBox trims so an icon fills
// its size. Its near white clouds vanish on a light page and its deep blue
// rain on a dark one, so each background recolors what it would lose.
const (
	iconSourceBox = `viewBox="0 0 128 128"`
	iconViewBox   = `viewBox="16 16 96 96"`
)

var (
	iconsOnDark  = strings.NewReplacer(iconSourceBox, iconViewBox, "#0A5AD4", "#38BDF8")
	iconsOnLight = strings.NewReplacer(iconSourceBox, iconViewBox,
		"#F3F7FE", "#CBD5E1", "#E6EFFC", "#A8B6CB", "#E2E8F0", "#94A3B8", "#86C3DB", "#4A9FC4")
)

type weatherIconKey struct {
	name    string
	onLight bool
}

var weatherIcons sync.Map // weatherIconKey to *myui.SVG

// weatherIconName is the icon file for a weather code by day or night.
func weatherIconName(code int, day bool) string {
	suffix := "-night"
	if day {
		suffix = "-day"
	}
	switch weather.SkyOf(code) {
	case weather.SkyClear:
		return "clear" + suffix
	case weather.SkyPartly:
		return "partly-cloudy" + suffix
	case weather.SkyFog:
		return "fog"
	case weather.SkyRain:
		return "rain"
	case weather.SkySnow:
		return "snow"
	case weather.SkyThunder:
		return "thunderstorms-rain"
	default:
		return "overcast"
	}
}

// weatherIcon is the picture of a weather code, colored for a light or a dark
// background.
func weatherIcon(code int, day, onLight bool) *myui.SVG {
	key := weatherIconKey{weatherIconName(code, day), onLight}
	if icon, ok := weatherIcons.Load(key); ok {
		return icon.(*myui.SVG)
	}
	data, err := weatherIconFiles.ReadFile("icons/weather/" + key.name + ".svg")
	if err != nil {
		panic(err) // the files are part of the program
	}
	colors := iconsOnDark
	if onLight {
		colors = iconsOnLight
	}
	icon, _ := weatherIcons.LoadOrStore(key, myui.MustParseSVG([]byte(colors.Replace(string(data)))))
	return icon.(*myui.SVG)
}

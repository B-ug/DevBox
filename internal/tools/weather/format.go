package weather

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// The API gives China local time without a zone, so these only reformat what
// it sent and never convert between zones.
const (
	dateLayout   = "2006-01-02"
	minuteLayout = "2006-01-02T15:04"
)

var weekdays = [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

// Sky groups the API's WMO weather codes into what an icon can show.
type Sky int

// The skies, from clear to stormy.
const (
	SkyClear Sky = iota
	SkyPartly
	SkyCloudy
	SkyFog
	SkyRain
	SkySnow
	SkyThunder
)

// SkyOf is the sky of a WMO weather code. An unknown code is cloudy.
func SkyOf(code int) Sky {
	switch {
	case code == 0:
		return SkyClear
	case code == 1 || code == 2:
		return SkyPartly
	case code == 45 || code == 48:
		return SkyFog
	case code >= 51 && code <= 67, code >= 80 && code <= 82:
		return SkyRain
	case code >= 71 && code <= 77, code == 85 || code == 86:
		return SkySnow
	case code >= 95 && code <= 99:
		return SkyThunder
	default:
		return SkyCloudy
	}
}

// Degrees is a temperature rounded to whole degrees, such as "-5°".
func Degrees(v float64) string {
	return Number(math.Round(v)) + "°"
}

// Number is a reading without trailing zeros.
func Number(v float64) string {
	if v == 0 {
		v = 0 // drop the sign of -0, which would print as "-0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Wind joins a direction and a scale. Calm air has no direction.
func Wind(dir, scale string) string {
	if scale == "无风" {
		return scale
	}
	return strings.TrimSpace(dir + " " + scale)
}

// DayName names date against the report's date: "今天", "明天", then "周六".
func DayName(date, updatedAt string) string {
	day, err := time.Parse(dateLayout, date)
	if err != nil {
		return date
	}
	if len(updatedAt) >= len(dateLayout) {
		if today, err := time.Parse(dateLayout, updatedAt[:len(dateLayout)]); err == nil {
			switch {
			case day.Equal(today):
				return "今天"
			case day.Equal(today.AddDate(0, 0, 1)):
				return "明天"
			}
		}
	}
	return weekdays[day.Weekday()]
}

// DayDate is a forecast date such as "12月24日".
func DayDate(date string) string {
	return reformat(dateLayout, date, "1月2日")
}

// HourLabel is the clock time of an hourly step, such as "16:00".
func HourLabel(value string) string {
	return reformat(minuteLayout, value, "15:04")
}

// UpdatedLabel is the report's time, such as "12月24日 15:00".
func UpdatedLabel(value string) string {
	return reformat(minuteLayout, value, "1月2日 15:04")
}

// IssuedLabel is a warning's issue time, which carries its own zone.
func IssuedLabel(value string) string {
	return reformat(time.RFC3339, value, "1月2日 15:04")
}

// reformat rewrites value from one layout to another, and leaves a value it
// cannot read as it is.
func reformat(from, value, to string) string {
	at, err := time.Parse(from, value)
	if err != nil {
		return value
	}
	return at.Format(to)
}

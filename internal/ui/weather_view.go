package ui

import (
	"math"

	"devbox/internal/model"
	"devbox/internal/tools/weather"

	myui "github.com/egoist/mygo/ui"
)

const (
	weatherMaxWidth = 920
	// weatherHourStep thins the hourly forecast so 24 hours fit in one row.
	weatherHourStep = 2
)

func weatherReport(a *model.App, s *WeatherState, c *myui.Context, t *myui.Theme) {
	if s.failure != "" {
		note := s.failure
		if s.ok {
			note = "更新失败：" + note
		}
		myui.Text(c, note).TextColor(t.Danger).MinWidth(0)
	}
	if !s.ok {
		myui.Text(c, a.Weather.Name).FontSize(18).Bold()
		if s.running {
			myui.Text(c, "正在获取天气").TextColor(t.TextMuted)
		}
		return
	}
	report := s.report
	weatherOverview(c, a.Weather.Name, report)
	weatherWarnings(c, t, s, report.Warnings)
	if len(report.Hourly) > 0 {
		weatherCard(c, t, "24 小时预报", func() { weatherHours(c, t, report.Hourly) })
	}
	if len(report.Daily) > 0 {
		weatherCard(c, t, "7 天预报", func() { weatherDays(c, t, report) })
	}
	if len(report.Indices) > 0 {
		weatherIndices(c, t, report.Indices)
	}
	myui.Text(c, "数据来源 晴川观象 meteo.weishenai.cn · 图标 Meteocons（MIT）").FontSize(12).TextColor(t.TextMuted)
}

func weatherCard(c *myui.Context, t *myui.Theme, title string, body func()) {
	myui.Column(c).Padding(14, 16).Gap(10).Radius(14).Background(t.Surface).MinWidth(0).Children(func() {
		myui.Text(c, title).FontSize(13).Bold().TextColor(t.TextMuted)
		body()
	})
}

// overviewColors are the ends of the overview card's gradient. All are dark
// enough for white text in either theme.
func overviewColors(code int, day bool) (myui.Color, myui.Color) {
	switch weather.SkyOf(code) {
	case weather.SkyClear, weather.SkyPartly:
		if day {
			return myui.Hex("#1d4ed8"), myui.Hex("#0284c7")
		}
		return myui.Hex("#1e1b4b"), myui.Hex("#3730a3")
	case weather.SkyRain, weather.SkyThunder:
		return myui.Hex("#1e3a5f"), myui.Hex("#3b5b7d")
	case weather.SkySnow:
		return myui.Hex("#2f5d8c"), myui.Hex("#5b7a99")
	default:
		if day {
			return myui.Hex("#3f4f66"), myui.Hex("#64748b")
		}
		return myui.Hex("#1e293b"), myui.Hex("#3b475c")
	}
}

// weatherOverview is the card with the current conditions.
func weatherOverview(c *myui.Context, name string, report weather.Report) {
	now := report.Now
	from, to := overviewColors(now.WeatherCode, now.IsDay)
	white := myui.Hex("#ffffff")
	soft := myui.RGBA(255, 255, 255, 0.72)

	var today weather.Day
	if len(report.Daily) > 0 {
		today = report.Daily[0]
	}

	myui.Column(c).Padding(20, 22, 16).Gap(16).Radius(18).Gradient(from, to, 120).MinWidth(0).Children(func() {
		myui.Row(c).Gap(12).MinWidth(0).Children(func() {
			myui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				myui.Text(c, name).FontSize(18).Bold().TextColor(white).MinWidth(0)
				myui.Text(c, "发布于 "+weather.UpdatedLabel(report.UpdatedAt)).FontSize(12).TextColor(soft)
			})
			if today.Sunrise != "" {
				myui.Text(c, "日出 "+today.Sunrise+"　日落 "+today.Sunset).Shrink(0).FontSize(12).TextColor(soft)
			}
		})
		myui.Row(c).Gap(16).AlignItems(myui.Center).MinWidth(0).Children(func() {
			myui.Image(c, weatherIcon(now.WeatherCode, now.IsDay, false)).Size(96, 96).Shrink(0)
			myui.Text(c, weather.Degrees(now.Temp)).FontSize(60).Bold().TextColor(white).Shrink(0)
			myui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				myui.Text(c, now.Text).FontSize(20).Bold().TextColor(white)
				line := "体感 " + weather.Degrees(now.FeelsLike)
				if len(report.Daily) > 0 {
					line += "　最高 " + weather.Degrees(today.TempMax) + "　最低 " + weather.Degrees(today.TempMin)
				}
				myui.Text(c, line).TextColor(soft).MinWidth(0)
			})
		})
		myui.Row(c).Padding(10, 4).Radius(12).Background(myui.RGBA(255, 255, 255, 0.12)).MinWidth(0).Children(func() {
			for _, reading := range []struct {
				icon  string
				label string
				value string
			}{
				{"droplets", "湿度", weather.Number(now.Humidity) + "%"},
				{"wind", "风", weather.Wind(now.WindDir, now.WindScale)},
				{"gauge", "气压", weather.Number(math.Round(now.Pressure)) + " hPa"},
				{"cloud-rain", "降水", weather.Number(now.Precipitation) + " mm"},
				{"cloud-sun", "云量", weather.Number(now.Cloud) + "%"},
			} {
				myui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).AlignItems(myui.Center).Children(func() {
					myui.Row(c).Gap(4).AlignItems(myui.Center).Children(func() {
						myui.Icon(c, lucide(reading.icon)).Size(12, 12).TextColor(soft)
						myui.Text(c, reading.label).FontSize(11).TextColor(soft)
					})
					myui.Text(c, reading.value).FontSize(13).Bold().TextColor(white).NoWrap()
				})
			}
		})
	})
}

// weatherWarnings shows each warning as one short block that opens for the
// full text and the defense guide.
func weatherWarnings(c *myui.Context, t *myui.Theme, s *WeatherState, warnings []weather.Warning) {
	for _, warning := range warnings {
		color := t.Warning
		switch warning.LevelEN {
		case "red":
			color = t.Danger
		case "blue":
			color = t.Accent
		case "yellow":
			color = myui.Hex("#ca8a04")
		}
		open := s.open[warning.ID]
		myui.Column(c.Key("weather-warning-"+warning.ID)).Padding(10, 14).Gap(6).Radius(12).
			Background(color.Alpha(0.12)).Border(1, color.Alpha(0.35)).MinWidth(0).Children(func() {
			myui.Row(c).Gap(10).AlignItems(myui.Center).MinWidth(0).Children(func() {
				myui.Box(c).Size(8, 8).Radius(4).Background(color).Shrink(0)
				myui.Text(c, warning.Type+warning.Level+"预警").Bold().TextColor(color).Shrink(0)
				myui.Text(c, warning.Issuer+" · "+weather.IssuedLabel(warning.IssueTime)).
					Grow(1).MinWidth(0).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
				label := "详情"
				if open {
					label = "收起"
				}
				icon := lucide("info")
				if open {
					icon = lucide("circle-x")
				}
				if actionButton(c, icon, label).Shrink(0).FontSize(12).Clicked() {
					s.open[warning.ID] = !open
				}
			})
			if warning.Description != "" {
				text := myui.Text(c, warning.Description).FontSize(13).MinWidth(0)
				if open {
					text.Selectable()
				} else {
					text.MaxLines(1)
				}
			}
			if open && warning.DefenseGuide != "" {
				myui.Text(c, warning.DefenseGuide).FontSize(12).TextColor(t.TextMuted).Selectable().MinWidth(0)
			}
		})
	}
}

// weatherHours lays the next hours out in equal columns above a temperature
// curve whose points sit under the columns.
func weatherHours(c *myui.Context, t *myui.Theme, hours []weather.Hour) {
	var shown []weather.Hour
	for i := 0; i < len(hours); i += weatherHourStep {
		shown = append(shown, hours[i])
	}
	temps := make([]float64, len(shown))
	for i, hour := range shown {
		temps[i] = hour.Temp
	}
	myui.Column(c).Gap(4).MinWidth(0).Children(func() {
		myui.Row(c).MinWidth(0).Children(func() {
			for i, hour := range shown {
				label := weather.HourLabel(hour.Time)
				if i == 0 {
					label = "现在"
				}
				myui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(6).AlignItems(myui.Center).Children(func() {
					myui.Text(c, label).FontSize(11).TextColor(t.TextMuted).NoWrap()
					myui.Image(c, weatherIcon(hour.WeatherCode, hour.IsDay, !t.Dark)).Size(34, 34)
					myui.Text(c, weather.Degrees(hour.Temp)).Bold().NoWrap()
				})
			}
		})
		accent := t.Accent
		face := t.Surface
		myui.Box(c).Height(48).MinWidth(0).Label("温度曲线").Draw(func(p *myui.Painter, r myui.Rect) {
			drawTemperatureCurve(p, r, temps, accent, face)
		})
	})
}

func drawTemperatureCurve(p *myui.Painter, r myui.Rect, temps []float64, accent, face myui.Color) {
	if len(temps) == 0 {
		return
	}
	low, high := temps[0], temps[0]
	for _, v := range temps {
		low, high = min(low, v), max(high, v)
	}
	const inset = 6
	column := r.W / float32(len(temps))
	points := make([][2]float32, len(temps))
	for i, v := range temps {
		level := float32(0.5)
		if high > low {
			level = float32((v - low) / (high - low))
		}
		points[i] = [2]float32{r.X + column*(float32(i)+0.5), r.Y + r.H - inset - level*(r.H-2*inset)}
	}

	line, area := &myui.Path{}, &myui.Path{}
	line.MoveTo(points[0][0], points[0][1])
	area.MoveTo(points[0][0], r.Y+r.H).LineTo(points[0][0], points[0][1])
	for i := 1; i < len(points); i++ {
		from, to := points[i-1], points[i]
		// Flat tangents keep the curve from overshooting a temperature.
		middle := (from[0] + to[0]) / 2
		line.CubeTo(middle, from[1], middle, to[1], to[0], to[1])
		area.CubeTo(middle, from[1], middle, to[1], to[0], to[1])
	}
	area.LineTo(points[len(points)-1][0], r.Y+r.H).Close()

	p.FillPathGradient(area, myui.LinearGradient{From: accent.Alpha(0.28), To: accent.Alpha(0), Angle: 180})
	p.StrokePath(line, 2, accent)
	for _, point := range points {
		p.Fill(myui.Rect{X: point[0] - 4, Y: point[1] - 4, W: 8, H: 8}, accent, 4)
		p.Fill(myui.Rect{X: point[0] - 2, Y: point[1] - 2, W: 4, H: 4}, face, 2)
	}
}

// temperatureColor runs from blue in the cold to red in the heat.
func temperatureColor(v float64) myui.Color {
	stops := []struct {
		at    float64
		color myui.Color
	}{
		{-10, myui.Hex("#6366f1")},
		{0, myui.Hex("#38bdf8")},
		{10, myui.Hex("#34d399")},
		{20, myui.Hex("#fbbf24")},
		{30, myui.Hex("#f97316")},
		{38, myui.Hex("#ef4444")},
	}
	if v <= stops[0].at {
		return stops[0].color
	}
	for i := 1; i < len(stops); i++ {
		if v <= stops[i].at {
			from, to := stops[i-1], stops[i]
			return from.color.Mix(to.color, float32((v-from.at)/(to.at-from.at)))
		}
	}
	return stops[len(stops)-1].color
}

// weatherDays lists the days with each one's range placed on the week's.
func weatherDays(c *myui.Context, t *myui.Theme, report weather.Report) {
	low, high := report.Daily[0].TempMin, report.Daily[0].TempMax
	for _, day := range report.Daily {
		low, high = min(low, day.TempMin), max(high, day.TempMax)
	}
	track := t.Border.Alpha(0.6)
	text := t.Text
	myui.Column(c).MinWidth(0).Children(func() {
		for i, day := range report.Daily {
			if i > 0 {
				myui.Divider(c)
			}
			name := weather.DayName(day.Date, report.UpdatedAt)
			myui.Row(c).Padding(8, 0).Gap(10).AlignItems(myui.Center).MinWidth(0).Children(func() {
				myui.Column(c).Width(56).Shrink(0).Children(func() {
					myui.Text(c, name).Bold()
					myui.Text(c, weather.DayDate(day.Date)).FontSize(11).TextColor(t.TextMuted)
				})
				myui.Image(c, weatherIcon(day.WeatherCode, true, !t.Dark)).Size(38, 38).Shrink(0)
				myui.Text(c, day.Text).Width(68).Shrink(0).FontSize(13)
				myui.Text(c, weather.Degrees(day.TempMin)).Width(36).Shrink(0).TextAlign(myui.End).TextColor(t.TextMuted)

				marked := name == "今天"
				current := report.Now.Temp
				myui.Box(c).Grow(1).Height(12).MinWidth(48).Draw(func(p *myui.Painter, r myui.Rect) {
					span := high - low
					if span <= 0 {
						span = 1
					}
					at := func(v float64) float32 {
						return r.X + r.W*float32(min(max((v-low)/span, 0), 1))
					}
					y := r.Y + r.H/2 - 3
					p.Fill(myui.Rect{X: r.X, Y: y, W: r.W, H: 6}, track, 3)
					from, to := at(day.TempMin), at(day.TempMax)
					p.FillGradient(myui.Rect{X: from, Y: y, W: max(to-from, 6), H: 6},
						myui.LinearGradient{From: temperatureColor(day.TempMin), To: temperatureColor(day.TempMax), Angle: 90}, 3)
					if marked {
						x := at(current)
						p.Fill(myui.Rect{X: x - 5, Y: y - 2, W: 10, H: 10}, text, 5)
						p.Fill(myui.Rect{X: x - 3, Y: y, W: 6, H: 6}, temperatureColor(current), 3)
					}
				})

				myui.Text(c, weather.Degrees(day.TempMax)).Width(36).Shrink(0).Bold()
				myui.Text(c, weather.Wind(day.WindDir, day.WindScale)).Width(84).Shrink(0).FontSize(12).TextColor(t.TextMuted).TextAlign(myui.End)
			})
		}
	})
}

// weatherIndices shows the life indices as tiles.
func weatherIndices(c *myui.Context, t *myui.Theme, indices []weather.Index) {
	myui.Row(c).Gap(10).Wrap().AlignItems(myui.Stretch).MinWidth(0).Children(func() {
		for _, index := range indices {
			myui.Column(c).Grow(1).Basis(156).MinWidth(0).Padding(12, 14).Gap(4).Radius(14).Background(t.Surface).Children(func() {
				myui.Text(c, index.Name).FontSize(12).TextColor(t.TextMuted)
				myui.Text(c, index.Level).FontSize(17).Bold()
				myui.Text(c, index.Advice).FontSize(12).TextColor(t.TextMuted).MinWidth(0)
			})
		}
	})
}

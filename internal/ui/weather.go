package ui

import (
	"context"
	"strings"
	"time"

	"devbox/internal/model"
	"devbox/internal/tools/weather"

	"github.com/egoist/mygo"

	myui "github.com/egoist/mygo/ui"
)

// WeatherState is the weather tool's search, the report on screen, and the
// requests in flight.
type WeatherState struct {
	query    string
	cities   []weather.City
	onScreen bool
	wanted   bool

	// report belongs to the city reportID. ok is false until it arrives.
	report   weather.Report
	reportID string
	ok       bool
	gen      int
	cancel   context.CancelFunc
	running  bool
	at       time.Time
	failure  string

	searchGen    int
	searchCancel context.CancelFunc
	searching    bool
	searchNote   string

	// open holds the ids of the warnings shown in full.
	open map[string]bool
}

func newWeatherState() *WeatherState {
	return &WeatherState{open: map[string]bool{}}
}

// Leave stops refresh and search. A result that arrives afterwards is ignored.
func (s *WeatherState) Leave() {
	if s == nil || !s.onScreen {
		return
	}
	s.onScreen = false
	s.stopReport()
	s.stopSearch()
	s.query, s.cities, s.searchNote = "", nil, ""
}

func weatherWorkspace(a *model.App, editors *Editors, c *myui.Context) {
	s := editors.Weather
	t := c.Theme()
	prepareWeather(a, s, editors.window, c)
	if strings.TrimSpace(a.Weather.APIKey) == "" {
		weatherNeedsKey(a, editors, c, t)
		return
	}
	myui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
		weatherSearch(a, s, editors.window, c, t)
		myui.Scroll(c.Key("weather-scroll")).Grow(1).MinHeight(0).Children(func() {
			myui.Column(c).Padding(12, 24, 20).Gap(12).MinWidth(0).MaxWidth(weatherMaxWidth).Children(func() {
				weatherMatches(a, s, editors.window, c)
				weatherReport(a, s, c, t)
			})
		})
	})
}

func weatherNeedsKey(a *model.App, editors *Editors, c *myui.Context, t *myui.Theme) {
	myui.Column(c).Padding(pagePadY, pagePadX).Gap(12).MinWidth(0).Children(func() {
		myui.Row(c).Gap(8).AlignItems(myui.Center).MinWidth(0).Children(func() {
			myui.Icon(c, lucide("key")).Size(iconSize, iconSize).TextColor(t.TextMuted).Shrink(0)
			myui.Text(c, weather.ErrNoKey.Error()).MinWidth(0)
			helpHint(c, editors, "weather-key-needed", "天气密钥说明", "在 meteo.weishenai.cn 用邮箱注册后可以免费取得。")
		})
		myui.Row(c).Children(func() {
			if primaryAction(c, lucide("settings"), "打开设置").Clicked() {
				a.Selection = model.NavSettings
			}
		})
	})
}

// prepareWeather loads the report when the tool has just been shown, and
// refreshes it while it stays on screen.
func prepareWeather(a *model.App, s *WeatherState, win *mygo.Window, c *myui.Context) {
	if !s.onScreen {
		s.onScreen = true
		s.wanted = true
	}
	if strings.TrimSpace(a.Weather.APIKey) == "" {
		return
	}
	now := c.Now()
	due := !s.at.IsZero() && !now.Before(s.at.Add(weather.PollEvery))
	if !s.running && (s.wanted || due) {
		s.wanted = false
		s.startReport(a, win, now)
	}
	if c.WindowHidden() {
		return
	}
	wait := weather.PollEvery
	if !s.at.IsZero() {
		wait = max(weather.PollEvery-now.Sub(s.at), time.Second)
	}
	c.After(wait)
}

func weatherSearch(a *model.App, s *WeatherState, win *mygo.Window, c *myui.Context, t *myui.Theme) {
	now := c.Now()
	myui.Column(c).Shrink(0).Padding(12, 24, 0).Gap(8).MinWidth(0).Children(func() {
		myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
			field := myui.SearchField(c.Key("weather-city"), &s.query).Placeholder("搜索城市或区县，按回车").Label("城市").Width(280)
			if field.Submitted() {
				s.startSearch(a, win, now)
			}
			if actionButton(c, lucide("refresh-cw"), "刷新").Disabled(s.running).Shrink(0).Clicked() {
				s.startReport(a, win, now)
			}
			if s.searching {
				myui.Text(c, "正在搜索").TextColor(t.TextMuted)
			}
		})
		if s.searchNote != "" {
			myui.Text(c, s.searchNote).TextColor(t.TextMuted).MinWidth(0)
		}
	})
}

// weatherMatches offers the search results. Several places can share a name,
// so the ones not shown stay one click away.
func weatherMatches(a *model.App, s *WeatherState, win *mygo.Window, c *myui.Context) {
	if len(s.cities) < 2 {
		return
	}
	now := c.Now()
	myui.Row(c).Gap(8).Wrap().MinWidth(0).Children(func() {
		for _, city := range s.cities {
			button := myui.Button
			if city.ID == a.Weather.City {
				button = myui.PrimaryButton
			}
			if button(c.Key("weather-match-"+city.ID), city.DisplayName).Clicked() {
				s.choose(a, city, win, now)
			}
		}
	})
}

// choose shows city and remembers it.
func (s *WeatherState) choose(a *model.App, city weather.City, win *mygo.Window, now time.Time) {
	if a.Weather.City != city.ID || a.Weather.Name != city.DisplayName {
		a.Weather.City = city.ID
		a.Weather.Name = city.DisplayName
		persist(a)
	}
	s.startReport(a, win, now)
}

func (s *WeatherState) startReport(a *model.App, win *mygo.Window, now time.Time) {
	s.stopReport()
	id, key := a.Weather.City, a.Weather.APIKey
	if s.reportID != id {
		s.report, s.ok = weather.Report{}, false
		s.reportID = id
	}
	ctx, cancel := context.WithTimeout(context.Background(), weather.RequestTimeout)
	s.cancel = cancel
	gen := s.gen
	s.running = true
	s.failure = ""
	s.at = now
	base := weather.BaseURL
	run := func() {
		report, err := weather.FetchReport(ctx, base, key, id)
		publishWeather(win, func() { s.finishReport(report, err, gen) })
	}
	if win == nil {
		run()
		return
	}
	go run()
}

func (s *WeatherState) finishReport(report weather.Report, err error, gen int) {
	if gen != s.gen || !s.onScreen {
		return
	}
	s.stopReport()
	if err != nil {
		s.failure = err.Error()
		return
	}
	s.report = report
	s.ok = true
}

// stopReport drops the request in flight so a later result is ignored.
func (s *WeatherState) stopReport() {
	s.gen++
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.running = false
}

// startSearch looks the typed name up and shows the best match.
func (s *WeatherState) startSearch(a *model.App, win *mygo.Window, now time.Time) {
	name := strings.TrimSpace(s.query)
	if name == "" {
		return
	}
	s.stopSearch()
	ctx, cancel := context.WithTimeout(context.Background(), weather.RequestTimeout)
	s.searchCancel = cancel
	gen := s.searchGen
	s.searching = true
	s.searchNote = ""
	s.cities = nil
	base, key := weather.BaseURL, a.Weather.APIKey
	run := func() {
		cities, err := weather.SearchCities(ctx, base, key, name)
		publishWeather(win, func() {
			if gen != s.searchGen || !s.onScreen {
				return
			}
			s.stopSearch()
			switch {
			case err != nil:
				s.searchNote = err.Error()
			case len(cities) == 0:
				s.searchNote = "没有找到「" + name + "」"
			default:
				s.cities = cities
				s.choose(a, cities[0], win, now)
			}
		})
	}
	if win == nil {
		run()
		return
	}
	go run()
}

func (s *WeatherState) stopSearch() {
	s.searchGen++
	if s.searchCancel != nil {
		s.searchCancel()
		s.searchCancel = nil
	}
	s.searching = false
}

func publishWeather(win *mygo.Window, fn func()) {
	if win == nil {
		fn()
		return
	}
	win.Update(fn)
}

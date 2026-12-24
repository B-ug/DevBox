package ui

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"devbox/internal/config"
	"devbox/internal/model"
	"devbox/internal/tools/weather"

	myui "github.com/egoist/mygo/ui"
)

func TestWeatherNeedsKey(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
	}))
	defer server.Close()
	restoreWeatherBase(t, server.URL)

	a := model.New()
	_, tt := layoutTester(a, 1200, 900)
	if err := tt.Click("天气"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("请先在设置页填写天气 API Key") || calls.Load() != 0 {
		t.Fatalf("calls %d texts %q", calls.Load(), tt.Texts())
	}
	if err := tt.Click("打开设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.Selection != model.NavSettings || !tt.HasText("天气 API Key") {
		t.Fatalf("selection %s texts %q", a.Selection, tt.Texts())
	}
}

func TestWeatherPage(t *testing.T) {
	var reports atomic.Int32
	var broken atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if broken.Load() {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/v1/meteo/cities" {
			if r.URL.Query().Get("q") != "朝阳" {
				_, _ = w.Write([]byte(`{"cities": []}`))
				return
			}
			_, _ = w.Write([]byte(`{"cities": [
				{"id": "101010300", "display_name": "北京市 · 朝阳"},
				{"id": "101071201", "display_name": "辽宁省 · 朝阳市"}
			]}`))
			return
		}
		reports.Add(1)
		temp := map[string]string{"101010100": "-0.1", "101010300": "1.5", "101071201": "-7.5"}[r.URL.Query().Get("adcode")]
		_, _ = w.Write([]byte(`{
			"updated_at": "2026-12-24T15:00",
			"now": {"temp": ` + temp + `, "feels_like": -3.3, "text": "阴", "humidity": 53, "wind_dir": "东风", "wind_scale": "无风", "pressure": 1024, "cloud": 83},
			"warnings": [{"id": "w1", "type": "大雾", "level": "橙色", "level_en": "orange", "issue_time": "2026-12-24T14:51:00+08:00", "description": "能见度低。", "defense_guide": "减少户外活动。"}],
			"hourly": [{"time": "2026-12-24T16:00", "temp": -1.1, "text": "多云", "wind_scale": "1级"}],
			"daily": [{"date": "2026-12-25", "text": "晴", "temp_max": -2.9, "temp_min": -10, "wind_dir": "西北风", "wind_scale": "4级", "sunrise": "07:33", "sunset": "16:53"}],
			"indices": [{"name": "穿衣", "level": "寒冷", "advice": "注意防风。"}]
		}`))
	}))
	defer server.Close()
	restoreWeatherBase(t, server.URL)

	a := model.New()
	a.ConfigDir = t.TempDir()
	a.Weather.APIKey = "secret"
	_, tt := layoutTester(a, 1200, 900)
	if err := tt.Click("天气"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, text := range []string{
		"查看城市实况、气象预警和 7 天预报",
		"北京市",
		"0°",
		"体感 -3°　最高 -3°　最低 -10°",
		"53%",
		"无风",
		"1024 hPa",
		"发布于 12月24日 15:00",
		"日出 07:33　日落 16:53",
		"大雾橙色预警",
		"能见度低。",
		"现在",
		"明天",
		"12月25日",
		"注意防风。",
	} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q in %q", text, tt.Texts())
		}
	}
	if reports.Load() != 1 {
		t.Fatalf("reports %d", reports.Load())
	}
	if tt.HasText("减少户外活动。") {
		t.Fatalf("warning starts open: %q", tt.Texts())
	}
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("减少户外活动。") {
		t.Fatalf("warning did not open: %q", tt.Texts())
	}
	if err := tt.Click("收起"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("减少户外活动。") {
		t.Fatalf("warning did not close: %q", tt.Texts())
	}

	search := func(name string) {
		t.Helper()
		if err := tt.Click("城市"); err != nil {
			t.Fatal(err)
		}
		tt.Type(name)
		tt.Key(0, myui.KeyEnter)
		tt.Frame()
	}
	search("朝阳")
	if !tt.HasText("2°") || !tt.HasText("辽宁省 · 朝阳市") || a.Weather.City != "101010300" || reports.Load() != 2 {
		t.Fatalf("city %s reports %d texts %q", a.Weather.City, reports.Load(), tt.Texts())
	}
	if err := tt.Click("辽宁省 · 朝阳市"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("-8°") || a.Weather.City != "101071201" {
		t.Fatalf("city %s texts %q", a.Weather.City, tt.Texts())
	}
	file, err := config.Load(a.ConfigDir)
	if err != nil || file.Weather != (config.Weather{APIKey: "secret", City: "101071201", Name: "辽宁省 · 朝阳市"}) {
		t.Fatalf("%+v err %v", file.Weather, err)
	}

	tt.Advance(weather.PollEvery)
	if reports.Load() != 4 {
		t.Fatalf("after poll reports %d", reports.Load())
	}

	broken.Store(true)
	if err := tt.Click("刷新"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("更新失败：天气 API Key 无效或已重置") || !tt.HasText("-8°") {
		t.Fatalf("texts %q", tt.Texts())
	}
	broken.Store(false)

	if err := tt.Click("JSON"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(weather.PollEvery)
	if reports.Load() != 4 {
		t.Fatalf("after leave reports %d", reports.Load())
	}
}

func TestWeatherIgnoresOldReport(t *testing.T) {
	s := newWeatherState()
	s.onScreen = true
	s.gen = 2
	s.finishReport(weather.Report{}, nil, 1)
	if s.ok {
		t.Fatal("applied a replaced report")
	}
	s.onScreen = false
	s.finishReport(weather.Report{}, nil, 2)
	if s.ok {
		t.Fatal("applied a report after leaving")
	}
}

// Every code the API can send must have an embedded icon that parses.
func TestWeatherIcons(t *testing.T) {
	for code := range 100 {
		for _, day := range []bool{true, false} {
			for _, onLight := range []bool{true, false} {
				if weatherIcon(code, day, onLight) == nil {
					t.Fatalf("code %d day %v light %v", code, day, onLight)
				}
			}
		}
	}
}

func restoreWeatherBase(t *testing.T, base string) {
	t.Helper()
	previous := weather.BaseURL
	weather.BaseURL = base
	t.Cleanup(func() { weather.BaseURL = previous })
}

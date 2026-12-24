package weather

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchReport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/v1/meteo/weather" || q.Get("adcode") != "101010100" || q.Get("days") != "7" || q.Get("hours") != "24" {
			t.Errorf("request %s", r.URL)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("authorization %q", got)
		}
		_, _ = w.Write([]byte(`{
			"location": {"id": "101010100", "name": "北京", "display_name": "北京市"},
			"updated_at": "2026-12-24T15:00",
			"now": {"temp": -0.1, "feels_like": -3.3, "text": "阴", "humidity": 53, "wind_dir": "东风", "wind_scale": "无风", "pressure": 1024, "cloud": 83},
			"warnings": [{"title": "大风蓝色预警", "level_en": "blue"}],
			"hourly": [{"time": "2026-12-24T16:00", "temp": -1.1, "text": "多云"}],
			"daily": [{"date": "2026-12-24", "temp_max": 0.5, "temp_min": -4.8}],
			"indices": [{"name": "穿衣", "level": "寒冷", "advice": "注意防风。"}]
		}`))
	}))
	defer server.Close()

	report, err := FetchReport(context.Background(), server.URL, " secret ", "101010100")
	if err != nil {
		t.Fatal(err)
	}
	if report.Location.DisplayName != "北京市" || report.Now.Temp != -0.1 || len(report.Warnings) != 1 ||
		len(report.Hourly) != 1 || len(report.Daily) != 1 || len(report.Indices) != 1 {
		t.Fatalf("%+v", report)
	}
}

func TestSearchCities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/meteo/cities" || r.URL.Query().Get("q") != "朝阳" {
			t.Errorf("request %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"cities": [{"id": "101010300", "name": "朝阳", "display_name": "北京市 · 朝阳"}]}`))
	}))
	defer server.Close()

	cities, err := SearchCities(context.Background(), server.URL, "secret", " 朝阳 ")
	if err != nil || len(cities) != 1 || cities[0].ID != "101010300" {
		t.Fatalf("%+v %v", cities, err)
	}
}

func TestFetchErrors(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status == http.StatusFound {
			http.Redirect(w, r, "/elsewhere", status)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	for code, want := range map[int]error{
		http.StatusOK:                  ErrUnavailable,
		http.StatusFound:               errRequest,
		http.StatusUnauthorized:        ErrBadKey,
		http.StatusNotFound:            ErrNotFound,
		http.StatusTooManyRequests:     ErrRateLimited,
		http.StatusInternalServerError: errRequest,
	} {
		status = code
		if _, err := FetchReport(context.Background(), server.URL, "secret", "1"); !errors.Is(err, want) {
			t.Fatalf("status %d: %v", code, err)
		}
	}
	if _, err := FetchReport(context.Background(), server.URL, "  ", "1"); !errors.Is(err, ErrNoKey) {
		t.Fatalf("blank key: %v", err)
	}
}

func TestLabels(t *testing.T) {
	const updated = "2026-12-24T15:00"
	for got, want := range map[string]string{
		DayName("2026-12-24", updated):           "今天",
		DayName("2026-12-25", updated):           "明天",
		DayName("2026-12-26", updated):           "周六",
		DayDate("2026-12-26"):                    "12月26日",
		HourLabel("2026-12-24T16:00"):            "16:00",
		UpdatedLabel(updated):                    "12月24日 15:00",
		IssuedLabel("2026-12-24T14:51:00+08:00"): "12月24日 14:51",
		Degrees(-4.8):                            "-5°",
		Degrees(-0.1):                            "0°",
		Number(1025.1):                           "1025.1",
		Wind("东风", "无风"):                         "无风",
		Wind("西北风", "4级"):                        "西北风 4级",
	} {
		if got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestSkyOf(t *testing.T) {
	for code, want := range map[int]Sky{
		0: SkyClear, 2: SkyPartly, 3: SkyCloudy, 48: SkyFog, 51: SkyRain,
		81: SkyRain, 73: SkySnow, 86: SkySnow, 95: SkyThunder, 40: SkyCloudy,
	} {
		if got := SkyOf(code); got != want {
			t.Fatalf("code %d sky %d want %d", code, got, want)
		}
	}
}

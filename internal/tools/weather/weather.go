// Package weather reads China city weather from the Qingchuan Meteo API.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// RequestTimeout bounds one call.
	RequestTimeout = 15 * time.Second
	// PollEvery is how often the page refreshes the report it shows.
	PollEvery = 10 * time.Minute

	forecastDays  = "7"
	forecastHours = "24"
	searchLimit   = "10"
	maxBody       = 2 << 20
)

// BaseURL is the API origin. Tests point it at a local server.
var BaseURL = "https://meteo.weishenai.cn"

// The messages are shown on the page as they are.
var (
	ErrNoKey       = errors.New("请先在设置页填写天气 API Key")
	ErrBadKey      = errors.New("天气 API Key 无效或已重置")
	ErrRateLimited = errors.New("请求过于频繁，请稍后再试")
	ErrNotFound    = errors.New("没有找到这个城市")
	ErrUnavailable = errors.New("暂时没有天气数据")

	errRequest = errors.New("请求失败")
	errNetwork = errors.New("网络连接失败")
)

// client does not follow redirects, so the key is only sent to the API.
var client = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// City is one search result. ID is what FetchReport takes.
type City struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

// Now is the current conditions.
type Now struct {
	Temp          float64 `json:"temp"`
	FeelsLike     float64 `json:"feels_like"`
	Text          string  `json:"text"`
	WeatherCode   int     `json:"weather_code"`
	IsDay         bool    `json:"is_day"`
	Humidity      float64 `json:"humidity"`
	WindDir       string  `json:"wind_dir"`
	WindScale     string  `json:"wind_scale"`
	Pressure      float64 `json:"pressure"`
	Cloud         float64 `json:"cloud"`
	Precipitation float64 `json:"precipitation"`
}

// Hour is one hourly forecast step. Time is China time without a zone.
type Hour struct {
	Time        string  `json:"time"`
	Temp        float64 `json:"temp"`
	WeatherCode int     `json:"weather_code"`
	IsDay       bool    `json:"is_day"`
}

// Day is one daily forecast.
type Day struct {
	Date        string  `json:"date"`
	Text        string  `json:"text"`
	WeatherCode int     `json:"weather_code"`
	TempMax     float64 `json:"temp_max"`
	TempMin     float64 `json:"temp_min"`
	WindDir     string  `json:"wind_dir"`
	WindScale   string  `json:"wind_scale"`
	Sunrise     string  `json:"sunrise"`
	Sunset      string  `json:"sunset"`
}

// Warning is one meteorological warning in force. Type is the hazard, such
// as 大雾, and Level its color, such as 橙色.
type Warning struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Level        string `json:"level"`
	LevelEN      string `json:"level_en"`
	Issuer       string `json:"issuer"`
	IssueTime    string `json:"issue_time"`
	Description  string `json:"description"`
	DefenseGuide string `json:"defense_guide"`
}

// Index is one life index, such as what to wear.
type Index struct {
	Name   string `json:"name"`
	Level  string `json:"level"`
	Advice string `json:"advice"`
}

// Report is one city's weather.
type Report struct {
	Location  City      `json:"location"`
	UpdatedAt string    `json:"updated_at"`
	Now       *Now      `json:"now"`
	Warnings  []Warning `json:"warnings"`
	Hourly    []Hour    `json:"hourly"`
	Daily     []Day     `json:"daily"`
	Indices   []Index   `json:"indices"`
}

// FetchReport loads current conditions, warnings, and the forecasts of the
// city with id.
func FetchReport(ctx context.Context, base, key, id string) (Report, error) {
	var report Report
	query := url.Values{"adcode": {id}, "days": {forecastDays}, "hours": {forecastHours}}
	if err := getJSON(ctx, base, "/api/v1/meteo/weather", query, key, &report); err != nil {
		return Report{}, err
	}
	if report.Now == nil {
		return Report{}, ErrUnavailable
	}
	return report, nil
}

// SearchCities returns the cities and districts matching name, best first.
// No match is an empty list.
func SearchCities(ctx context.Context, base, key, name string) ([]City, error) {
	var payload struct {
		Cities []City `json:"cities"`
	}
	query := url.Values{"q": {strings.TrimSpace(name)}, "limit": {searchLimit}}
	if err := getJSON(ctx, base, "/api/v1/meteo/cities", query, key, &payload); err != nil {
		return nil, err
	}
	return payload.Cities, nil
}

func getJSON(ctx context.Context, base, path string, query url.Values, key string, dest any) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return ErrNoKey
	}
	endpoint := strings.TrimRight(base, "/") + path + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errRequest
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "DevBox")
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return context.Canceled
		}
		return errNetwork
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrBadKey
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	default:
		return errRequest
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return errNetwork
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return errRequest
	}
	return nil
}

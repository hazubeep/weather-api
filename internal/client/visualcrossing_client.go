package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/hazubeep/weather-api/internal/domain"
)

type currentConditionsRaw struct {
	Datetime   string   `json:"datetime"`
	Temp       float64  `json:"temp"`
	FeelsLike  float64  `json:"feelslike"`
	Humidity   float64  `json:"humidity"`
	Precip     *float64 `json:"precip"`
	PrecipType []string `json:"preciptype"`
	WindSpeed  float64  `json:"windspeed"`
	WindGust   *float64 `json:"windgust"`
	Visibility float64  `json:"visibility"`
	Conditions string   `json:"conditions"`
	Icon       string   `json:"icon"`
	Sunrise    string   `json:"sunrise"`
	Sunset     string   `json:"sunset"`
}

type visualCrossingResponse struct {
	ResolvedAddress   string               `json:"resolvedAddress"`
	CurrentConditions currentConditionsRaw `json:"currentConditions"`
}

type visualCrossingClient struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

func NewVisualCrossingClient(apiKey string) *visualCrossingClient {
	return &visualCrossingClient{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    "https://weather.visualcrossing.com/VisualCrossingWebServices/rest/services/timeline",
	}
}

func toDomain(raw visualCrossingResponse) domain.Weather {
	windGust := 0.0
	if raw.CurrentConditions.WindGust != nil {
		windGust = *raw.CurrentConditions.WindGust
	}

	precip := 0.0
	if raw.CurrentConditions.Precip != nil {
		precip = *raw.CurrentConditions.Precip
	}

	return domain.Weather{
		City:        raw.ResolvedAddress,
		Timestamp:   raw.CurrentConditions.Datetime,
		Temperature: raw.CurrentConditions.Temp,
		FeelsLike:   raw.CurrentConditions.FeelsLike,
		Humidity:    raw.CurrentConditions.Humidity,
		Condition:   raw.CurrentConditions.Conditions,
		Icon:        raw.CurrentConditions.Icon,
		WindSpeed:   raw.CurrentConditions.WindSpeed,
		WindGust:    windGust,
		Precip:      precip,
		PrecipType:  raw.CurrentConditions.PrecipType,
		Sunrise:     raw.CurrentConditions.Sunrise,
		Sunset:      raw.CurrentConditions.Sunset,
		Visibility:  raw.CurrentConditions.Visibility,
	}
}

func (c *visualCrossingClient) FetchWeather(ctx context.Context, city string) (domain.Weather, error) {

	escaped := url.PathEscape(city)
	urlStr := fmt.Sprintf(
		"%s/%s?key=%s&include=current&unitGroup=metric&contentType=json",
		c.baseURL, escaped, c.apiKey,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return domain.Weather{}, fmt.Errorf("Failed to make request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.Weather{}, fmt.Errorf("failed to connect to Visual Crossing: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Weather{}, fmt.Errorf("visual crossing returns a status of: %d", resp.StatusCode)
	}

	var raw visualCrossingResponse
	if err = json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return domain.Weather{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return toDomain(raw), nil
}

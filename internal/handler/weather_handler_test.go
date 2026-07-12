package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hazubeep/weather-api/internal/domain"
	"github.com/hazubeep/weather-api/internal/service"
)

type fakeCache struct {
	get func(ctx context.Context, city string) (domain.Weather, error)
	set func(ctx context.Context, city string, data domain.Weather) error
}

func (f *fakeCache) Get(ctx context.Context, city string) (domain.Weather, error) {
	return f.get(ctx, city)
}

func (f *fakeCache) Set(ctx context.Context, city string, data domain.Weather) error {
	return f.set(ctx, city, data)
}

type fakeProvider struct {
	fetch func(ctx context.Context, city string) (domain.Weather, error)
}

func (f *fakeProvider) FetchWeather(ctx context.Context, city string) (domain.Weather, error) {
	return f.fetch(ctx, city)
}

func TestGetWeather_OK(t *testing.T) {
	cache := &fakeCache{
		get: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{}, errors.New("cache miss")
		},
		set: func(ctx context.Context, city string, data domain.Weather) error {
			return nil
		},
	}
	provider := &fakeProvider{
		fetch: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{City: city, Temperature: 25.5}, nil
		},
	}

	svc := service.NewWeatherService(cache, provider)
	h := NewWeatherHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/weather?city=bandung", nil)
	w := httptest.NewRecorder()

	h.GetWeather(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body := w.Body.String()
	if !strings.Contains(body, "bandung") {
		t.Fatalf("expected response body to contain city name, got %q", body)
	}
}

func TestGetWeather_MethodNotAllowed(t *testing.T) {
	cache := &fakeCache{}
	provider := &fakeProvider{}
	svc := service.NewWeatherService(cache, provider)
	h := NewWeatherHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/weather?city=bandung", nil)
	w := httptest.NewRecorder()

	h.GetWeather(w, req)

	if w.Result().StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", w.Result().StatusCode)
	}
}

func TestGetWeather_BadRequestWhenCityEmpty(t *testing.T) {
	cache := &fakeCache{}
	provider := &fakeProvider{}
	svc := service.NewWeatherService(cache, provider)
	h := NewWeatherHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/weather", nil)
	w := httptest.NewRecorder()

	h.GetWeather(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Result().StatusCode)
	}
}

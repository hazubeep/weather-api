package service

import (
	"context"
	"errors"
	"testing"

	"github.com/hazubeep/weather-api/internal/domain"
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

func TestGetWeather_CacheHit(t *testing.T) {
	cache := &fakeCache{
		get: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{City: city}, nil
		},
		set: func(ctx context.Context, city string, data domain.Weather) error {
			t.Fatal("Set should not be called on cache hit")
			return nil
		},
	}
	provider := &fakeProvider{
		fetch: func(ctx context.Context, city string) (domain.Weather, error) {
			t.Fatal("provider should not be called on cache hit")
			return domain.Weather{}, nil
		},
	}

	svc := NewWeatherService(cache, provider)
	got, err := svc.GetWeather(context.Background(), "bandung")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.City != "bandung" {
		t.Fatalf("expected city bandung, got %s", got.City)
	}
}

func TestGetWeather_CacheMissUsesProvider(t *testing.T) {
	setCalled := false
	cache := &fakeCache{
		get: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{}, errors.New("cache miss")
		},
		set: func(ctx context.Context, city string, data domain.Weather) error {
			setCalled = true
			return nil
		},
	}
	provider := &fakeProvider{
		fetch: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{City: city, Temperature: 20.0}, nil
		},
	}

	svc := NewWeatherService(cache, provider)
	got, err := svc.GetWeather(context.Background(), "jakarta")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !setCalled {
		t.Fatal("expected cache Set to be called on cache miss")
	}
	if got.City != "jakarta" {
		t.Fatalf("expected city jakarta, got %s", got.City)
	}
}

func TestGetWeather_ProviderErrorReturnsError(t *testing.T) {
	cache := &fakeCache{
		get: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{}, errors.New("cache miss")
		},
		set: func(ctx context.Context, city string, data domain.Weather) error {
			t.Fatal("Set should not be called when provider fails")
			return nil
		},
	}
	provider := &fakeProvider{
		fetch: func(ctx context.Context, city string) (domain.Weather, error) {
			return domain.Weather{}, errors.New("provider error")
		},
	}

	svc := NewWeatherService(cache, provider)
	_, err := svc.GetWeather(context.Background(), "medan")
	if err == nil {
		t.Fatal("expected error when provider fails")
	}
}

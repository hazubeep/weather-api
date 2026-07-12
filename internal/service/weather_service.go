package service

import (
	"context"
	"log"
	"strings"

	"github.com/hazubeep/weather-api/internal/domain"
)

type WeatherService struct {
	cache    domain.WeatherCache
	provider domain.WeatherProvider
}

func NewWeatherService(cache domain.WeatherCache, provider domain.WeatherProvider) *WeatherService {
	return &WeatherService{cache: cache, provider: provider}
}

// TODO: Pisahkan error handling koneksi dan caching redis
func (s *WeatherService) GetWeather(ctx context.Context, city string) (domain.Weather, error) {

	normalized := strings.ToLower(strings.TrimSpace(city))

	cached, err := s.cache.Get(ctx, normalized)
	if err == nil {
		log.Printf("cache hit for city: %s", city)
		return cached, nil
	}

	log.Printf("cache miss for city: %s, fetching from provider", city)

	fresh, err := s.provider.FetchWeather(ctx, city)
	if err != nil {
		return domain.Weather{}, err
	}

	if err := s.cache.Set(ctx, normalized, fresh); err != nil {
		log.Printf("failed to save to cache for city %s: %v", city, err)
	}

	return fresh, nil

}

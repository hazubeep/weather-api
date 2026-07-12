package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hazubeep/weather-api/internal/domain"
	"github.com/redis/go-redis/v9"
)

func TestRedisWeatherCache_SetGet(t *testing.T) {
	m, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	client := redis.NewClient(&redis.Options{Addr: m.Addr()})
	cache := NewRedisWeatherCache(client, 5*time.Minute)

	ctx := context.Background()
	weather := domain.Weather{City: "Surabaya", Temperature: 29.0}

	if err := cache.Set(ctx, "surabaya", weather); err != nil {
		t.Fatalf("set failed: %v", err)
	}

	got, err := cache.Get(ctx, "surabaya")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}

	if got.City != weather.City || got.Temperature != weather.Temperature {
		t.Fatalf("expected %#v, got %#v", weather, got)
	}
}

func TestRedisWeatherCache_GetMiss(t *testing.T) {
	m, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	client := redis.NewClient(&redis.Options{Addr: m.Addr()})
	cache := NewRedisWeatherCache(client, 5*time.Minute)

	_, err = cache.Get(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for cache miss")
	}
}

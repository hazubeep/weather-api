package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/hazubeep/weather-api/internal/domain"
	"github.com/redis/go-redis/v9"
)

type RedisWeatherCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisWeatherCache(client *redis.Client, ttl time.Duration) *RedisWeatherCache {
	return &RedisWeatherCache{
		client: client,
		ttl:    ttl,
	}
}

func (r *RedisWeatherCache) Get(ctx context.Context, city string) (domain.Weather, error) {
	key := "weather:" + city

	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return domain.Weather{}, errors.New("cache miss")
	}

	if err != nil {
		return domain.Weather{}, err
	}

	var weather domain.Weather
	if err := json.Unmarshal([]byte(val), &weather); err != nil {
		return domain.Weather{}, err
	}

	return weather, nil
}

func (r *RedisWeatherCache) Set(ctx context.Context, city string, data domain.Weather) error {
	key := "weather:" + city

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, key, jsonData, r.ttl).Err()
}

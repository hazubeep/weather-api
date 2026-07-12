package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/hazubeep/weather-api/internal/client"
	"github.com/hazubeep/weather-api/internal/config"
	"github.com/hazubeep/weather-api/internal/handler"
	"github.com/hazubeep/weather-api/internal/repository"
	"github.com/hazubeep/weather-api/internal/service"
	"github.com/redis/go-redis/v9"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	cache := repository.NewRedisWeatherCache(rdb, cfg.Cache.TTL)
	provider := client.NewVisualCrossingClient(cfg.Weather.APIKey)
	weatherService := service.NewWeatherService(cache, provider)
	weatherHandler := handler.NewWeatherHandler(weatherService)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/api/weather", weatherHandler.GetWeather)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("server running at %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

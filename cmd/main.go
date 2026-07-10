package main

import (
	"context"
	"log"
	"net/http"

	// "net/http"
	"time"

	"github.com/hazubeep/weather-api/internal/client"
	"github.com/hazubeep/weather-api/internal/config"
	"github.com/hazubeep/weather-api/internal/handler"
	"github.com/hazubeep/weather-api/internal/repository"
	"github.com/hazubeep/weather-api/internal/service"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config.Load()

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Address,
	})

	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	cache := repository.NewRedisWeatherCache(rdb, 1*time.Minute)
	provider := client.NewVisualCrossingClient(cfg.VisualCrossingApiKey)
	weatherService := service.NewWeatherService(cache, provider)
	weatherHandler := handler.NewWeatherHandler(weatherService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /weather", weatherHandler.GetWeather)

	log.Println("server berjalan di :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

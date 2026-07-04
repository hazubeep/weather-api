package config

import (
	"os"
	"strconv"
)

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type Config struct {
	Port                 string
	VisualCrossingApiKey string
	Redis                RedisConfig
}

func Load() *Config {

	dbIndex, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	return &Config{
		Port:                 os.Getenv("PORT"),
		VisualCrossingApiKey: os.Getenv("VISUALCROSSING_WEATHER_API"),
		Redis: RedisConfig{
			Host:     os.Getenv("REDIS_HOST"),
			Port:     os.Getenv("REDIS_PORT"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       dbIndex,
		},
	}
}

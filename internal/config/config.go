package config

import (
	"fmt"
	"os"
	"strconv"
)

type RedisConfig struct {
	Address  string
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
	redisAddr := fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT"))

	return &Config{
		Port:                 os.Getenv("PORT"),
		VisualCrossingApiKey: os.Getenv("VISUALCROSSING_WEATHER_API"),
		Redis: RedisConfig{
			Address:  redisAddr,
			Host:     os.Getenv("REDIS_HOST") + os.Getenv("REDIS_PORT"),
			Port:     os.Getenv("REDIS_PORT"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       dbIndex,
		},
	}
}

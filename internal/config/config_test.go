package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadUsesDefaults(t *testing.T) {
	os.Setenv("WEATHER_API_KEY", "test-key")
	os.Unsetenv("REDIS_ADDR")
	os.Unsetenv("SERVER_PORT")
	os.Unsetenv("CACHE_TTL")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Fatalf("expected default server port 8080, got %d", cfg.Server.Port)
	}

	if cfg.Redis.Addr != "localhost:6379" {
		t.Fatalf("expected default redis addr localhost:6379, got %q", cfg.Redis.Addr)
	}

	if cfg.Cache.TTL != 30*time.Minute {
		t.Fatalf("expected default cache ttl 30m, got %v", cfg.Cache.TTL)
	}
}

func TestLoadValidationFailsWhenApiKeyMissing(t *testing.T) {
	os.Unsetenv("WEATHER_API_KEY")
	os.Setenv("REDIS_ADDR", "localhost:6379")

	_, err := Load()
	if err == nil {
		t.Fatal("expected validation error when WEATHER_API_KEY is missing")
	}
}

func TestGetEnvAsDurationFallsBackOnInvalidValue(t *testing.T) {
	os.Setenv("CACHE_TTL", "not-a-duration")
	os.Setenv("WEATHER_API_KEY", "test-key")
	os.Setenv("REDIS_ADDR", "localhost:6379")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Cache.TTL != 30*time.Minute {
		t.Fatalf("expected fallback duration 30m, got %v", cfg.Cache.TTL)
	}
}

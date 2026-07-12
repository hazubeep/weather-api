package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchWeatherSuccess(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "test-key" {
			t.Fatalf("expected key test-key, got %q", r.URL.Query().Get("key"))
		}

		resp := visualCrossingResponse{
			ResolvedAddress: "Bandung, Indonesia",
			CurrentConditions: currentConditionsRaw{
				Datetime:   "2026-07-12",
				Temp:       28.5,
				FeelsLike:  30.0,
				Humidity:   78,
				Precip:     nil,
				PrecipType: []string{"rain"},
				WindSpeed:  4.2,
				Visibility: 10.0,
				Conditions: "Rain",
				Icon:       "rain",
				Sunrise:    "06:00:00",
				Sunset:     "18:00:00",
			},
		}

		json.NewEncoder(w).Encode(resp)
	}))
	defer testServer.Close()

	client := &visualCrossingClient{
		apiKey:     "test-key",
		httpClient: testServer.Client(),
		baseURL:    testServer.URL,
	}

	weather, err := client.FetchWeather(context.Background(), "Bandung")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if weather.City != "Bandung, Indonesia" {
		t.Fatalf("expected resolved address Bandung, Indonesia, got %s", weather.City)
	}
}

func TestFetchWeatherStatusError(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer testServer.Close()

	client := &visualCrossingClient{
		apiKey:     "test-key",
		httpClient: testServer.Client(),
		baseURL:    testServer.URL,
	}

	_, err := client.FetchWeather(context.Background(), "Bandung")
	if err == nil {
		t.Fatal("expected error when service returns non-200")
	}
}

package domain

import (
	"context"
)

type Weather struct {
	City        string
	Timestamp   string
	Temperature float64
	FeelsLike   float64
	Humidity    float64
	Condition   string
	Icon        string
	WindSpeed   float64
	WindGust    float64
	Precip      float64
	PrecipType  []string
	Sunrise     string
	Sunset      string
	Visibility  float64
}

type WeatherCache interface {
	Get(ctx context.Context, city string) (Weather, error)
	Set(ctx context.Context, city string, data Weather) error
}

type WeatherProvider interface {
	FetchWeather(ctx context.Context, city string) (Weather, error)
}

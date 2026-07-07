package domain

// TODO: Tentukan field mana saja yang akan ditampilkan ke end-user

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

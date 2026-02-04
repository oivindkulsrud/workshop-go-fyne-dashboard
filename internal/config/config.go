package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	WeatherLatitude        float64
	WeatherLongitude       float64
	RSSFeedURL             string
	TimeRefreshInterval    time.Duration
	WeatherRefreshInterval time.Duration
	RSSRefreshInterval     time.Duration
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Default to Oslo coordinates
	latitude := 59.91
	longitude := 10.75

	// Override with environment variables if provided
	if latStr := os.Getenv("WEATHER_LATITUDE"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			latitude = lat
		}
	}
	if lonStr := os.Getenv("WEATHER_LONGITUDE"); lonStr != "" {
		if lon, err := strconv.ParseFloat(lonStr, 64); err == nil {
			longitude = lon
		}
	}

	return &Config{
		WeatherLatitude:        latitude,
		WeatherLongitude:       longitude,
		RSSFeedURL:             "https://www.nrk.no/nyheter/siste.rss",
		TimeRefreshInterval:    1 * time.Second,
		WeatherRefreshInterval: 10 * time.Minute,
		RSSRefreshInterval:     5 * time.Minute,
	}, nil
}

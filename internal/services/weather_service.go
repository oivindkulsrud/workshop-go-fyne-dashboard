package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WeatherData holds weather information
type WeatherData struct {
	Temperature float64
	WindSpeed   float64
	Condition   string
}

// OpenMeteoResponse represents the Open-Meteo API response structure
type OpenMeteoResponse struct {
	Current struct {
		Time          string  `json:"time"`
		Temperature2m float64 `json:"temperature_2m"`
		WindSpeed10m  float64 `json:"wind_speed_10m"`
	} `json:"current"`
}

// WeatherService handles fetching weather data
type WeatherService struct {
	latitude  float64
	longitude float64
	client    *http.Client
}

// NewWeatherService creates a new weather service
func NewWeatherService(latitude, longitude float64) *WeatherService {
	return &WeatherService{
		latitude:  latitude,
		longitude: longitude,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchWeather fetches current weather data from Open-Meteo
func (s *WeatherService) FetchWeather() (*WeatherData, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.2f&longitude=%.2f&current=temperature_2m,wind_speed_10m",
		s.latitude, s.longitude)

	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned status: %d", resp.StatusCode)
	}

	var weatherResp OpenMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResp); err != nil {
		return nil, fmt.Errorf("failed to parse weather response: %w", err)
	}

	// Determine condition based on temperature (simple logic)
	condition := "Clear"
	temp := weatherResp.Current.Temperature2m
	if temp < 0 {
		condition = "Cold"
	} else if temp > 25 {
		condition = "Hot"
	} else if temp > 15 {
		condition = "Warm"
	} else {
		condition = "Cool"
	}

	return &WeatherData{
		Temperature: weatherResp.Current.Temperature2m,
		WindSpeed:   weatherResp.Current.WindSpeed10m,
		Condition:   condition,
	}, nil
}

package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"weather-cli/models"
)

func GetWeather(city string) (*models.WeatherResponse, error) {
	apikey := os.Getenv("OPENWEATHER_API_KEY")
	if apikey == "" {
		return nil, fmt.Errorf("OPENWEATHER_API_KEY is not set")
	}

	url := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric",
		url.QueryEscape(city), apikey,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("weather API returned %s: %s", resp.Status, string(body))
	}

	var weather models.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weather); err != nil {
		return nil, fmt.Errorf("failed to decode weather data: %w", err)
	}

	return &weather, nil
}

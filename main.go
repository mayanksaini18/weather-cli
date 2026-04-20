package main

import (
	"fmt"
	"os"
	"strings"
	"weather-cli/services"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: weather-cli <city>")
		return
	}
	city := strings.Join(os.Args[1:], " ")

	weather, err := services.GetWeather(city)
	if err != nil {
		fmt.Printf("Error fetching weather: %v\n", err)
		return
	}

	fmt.Printf("Weather in %s:\n", weather.Name)
	fmt.Printf("Temperature: %.1f°C\n", weather.Main.Temp)
	fmt.Printf("Humidity: %d%%\n", weather.Main.Humidity)
	if len(weather.Weather) > 0 {
		fmt.Printf("Description: %s\n", weather.Weather[0].Description)
	}

}

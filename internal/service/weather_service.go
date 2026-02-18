package service

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/benderxyz/weatherbot/internal/config"
	"github.com/benderxyz/weatherbot/internal/model"
)

type WeatherService struct {
	apiKey string
	apiURL string
	client *http.Client
}

func NewWeatherService(cfg config.WeatherConfig) *WeatherService {
	return &WeatherService{
		apiKey: cfg.APIKey,
		apiURL: cfg.APIURL,
		client: &http.Client{},
	}
}

func (s *WeatherService) GetWeather(city string) (*model.Weather, error) {
	url := fmt.Sprintf("%s/weather?q=%s&appid=%s&units=metric&lang=ru", s.apiURL, city, s.apiKey)

	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var weatherResp model.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	weather := &model.Weather{
		City:        weatherResp.Name,
		Temp:        weatherResp.Main.Temp,
		FeelsLike:   weatherResp.Main.FeelsLike,
		Humidity:    weatherResp.Main.Humidity,
		Description: weatherResp.Weather[0].Description,
		Icon:        weatherResp.Weather[0].Icon,
		WindSpeed:   weatherResp.Wind.Speed,
	}

	return weather, nil
}

package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	log "github.com/sirupsen/logrus"
)

const openMeteoURL = "https://api.open-meteo.com/v1/forecast"

// openMeteoResponse is the raw response shape from the Open-Meteo API.
type openMeteoResponse struct {
	Current openMeteoCurrent `json:"current"`
	Daily   openMeteoDaily   `json:"daily"`
}

type openMeteoCurrent struct {
	Temperature2m       float64 `json:"temperature_2m"`
	ApparentTemperature float64 `json:"apparent_temperature"`
	Windspeed10m        float64 `json:"windspeed_10m"`
	Weathercode         int     `json:"weathercode"`
}

type openMeteoDaily struct {
	Time                      []string  `json:"time"`
	Weathercode               []int     `json:"weathercode"`
	Temperature2mMax          []float64 `json:"temperature_2m_max"`
	Temperature2mMin          []float64 `json:"temperature_2m_min"`
	PrecipitationProbabilityMax []int   `json:"precipitation_probability_max"`
	UVIndexMax                []float64 `json:"uv_index_max"`
}

// WeatherCurrent holds the processed current weather data.
type WeatherCurrent struct {
	TempC            float64 `json:"temp_c"`
	FeelsLikeC       float64 `json:"feels_like_c"`
	WindspeedKmh     float64 `json:"windspeed_kmh"`
	Weathercode      int     `json:"weathercode"`
	Description      string  `json:"description"`
	Emoji            string  `json:"emoji"`
	PrecipProbability int    `json:"precip_probability"`
}

// WeatherDailyEntry holds the processed daily forecast entry.
type WeatherDailyEntry struct {
	Date              string  `json:"date"`
	Weathercode       int     `json:"weathercode"`
	Emoji             string  `json:"emoji"`
	Description       string  `json:"description"`
	MaxC              float64 `json:"max_c"`
	MinC              float64 `json:"min_c"`
	PrecipProbability int     `json:"precip_probability"`
	UVIndex           float64 `json:"uv_index"`
}

// WeatherResponse is the processed response returned to the caller.
type WeatherResponse struct {
	Current WeatherCurrent      `json:"current"`
	Daily   []WeatherDailyEntry `json:"daily"`
}

// weatherCodeInfo returns the emoji and description for a WMO weather code.
func weatherCodeInfo(code int) (string, string) {
	switch {
	case code == 0:
		return "☀️", "Clear sky"
	case code == 1:
		return "🌤️", "Mainly clear"
	case code == 2:
		return "⛅", "Partly cloudy"
	case code == 3:
		return "☁️", "Overcast"
	case code == 45 || code == 48:
		return "🌫️", "Foggy"
	case code == 51 || code == 53 || code == 55:
		return "🌦️", "Drizzle"
	case code == 61 || code == 63 || code == 65:
		return "🌧️", "Rain"
	case code == 71 || code == 73 || code == 75:
		return "❄️", "Snow"
	case code == 77:
		return "🌨️", "Snow grains"
	case code == 80 || code == 81 || code == 82:
		return "🌧️", "Showers"
	case code == 85 || code == 86:
		return "❄️", "Snow showers"
	case code == 95:
		return "⛈️", "Thunderstorm"
	case code == 96 || code == 99:
		return "⛈️", "Severe thunderstorm"
	default:
		return "🌡️", "Unknown"
	}
}

// GetWeather fetches current and daily forecast data from Open-Meteo for the given coordinates.
func GetWeather(lat, lng float64) (*WeatherResponse, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%g", lat))
	params.Set("longitude", fmt.Sprintf("%g", lng))
	params.Set("current", "temperature_2m,weathercode,apparent_temperature,windspeed_10m")
	params.Set("daily", "weathercode,temperature_2m_max,temperature_2m_min,precipitation_probability_max,uv_index_max")
	params.Set("timezone", "auto")
	params.Set("forecast_days", "3")

	req, err := http.NewRequest(http.MethodGet, openMeteoURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("building open-meteo request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		log.WithError(err).Error("open-meteo request failed")
		return nil, fmt.Errorf("calling open-meteo: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading open-meteo response: %w", err)
	}

	log.WithFields(log.Fields{"status": resp.StatusCode, "body_len": len(body)}).Debug("open-meteo response")

	if resp.StatusCode != http.StatusOK {
		log.WithFields(log.Fields{"status": resp.StatusCode, "body": string(body)}).Error("open-meteo non-200")
		return nil, fmt.Errorf("open-meteo returned status %d: %s", resp.StatusCode, string(body))
	}

	var raw openMeteoResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parsing open-meteo response: %w", err)
	}

	// Today's precip probability from daily[0] (current endpoint doesn't provide it).
	todayPrecip := 0
	if len(raw.Daily.PrecipitationProbabilityMax) > 0 {
		todayPrecip = raw.Daily.PrecipitationProbabilityMax[0]
	}

	currentEmoji, currentDesc := weatherCodeInfo(raw.Current.Weathercode)
	result := &WeatherResponse{
		Current: WeatherCurrent{
			TempC:             raw.Current.Temperature2m,
			FeelsLikeC:        raw.Current.ApparentTemperature,
			WindspeedKmh:      raw.Current.Windspeed10m,
			Weathercode:       raw.Current.Weathercode,
			Description:       currentDesc,
			Emoji:             currentEmoji,
			PrecipProbability: todayPrecip,
		},
		Daily: []WeatherDailyEntry{},
	}

	// Build daily entries safely — guard against mismatched slice lengths.
	n := len(raw.Daily.Time)
	for _, s := range []int{
		len(raw.Daily.Weathercode),
		len(raw.Daily.Temperature2mMax),
		len(raw.Daily.Temperature2mMin),
	} {
		if s < n {
			n = s
		}
	}

	for i := 0; i < n; i++ {
		emoji, desc := weatherCodeInfo(raw.Daily.Weathercode[i])
		entry := WeatherDailyEntry{
			Date:        raw.Daily.Time[i],
			Weathercode: raw.Daily.Weathercode[i],
			Emoji:       emoji,
			Description: desc,
			MaxC:        raw.Daily.Temperature2mMax[i],
			MinC:        raw.Daily.Temperature2mMin[i],
		}
		if i < len(raw.Daily.PrecipitationProbabilityMax) {
			entry.PrecipProbability = raw.Daily.PrecipitationProbabilityMax[i]
		}
		if i < len(raw.Daily.UVIndexMax) {
			entry.UVIndex = raw.Daily.UVIndexMax[i]
		}
		result.Daily = append(result.Daily, entry)
	}

	return result, nil
}

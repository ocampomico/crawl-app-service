package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	log "github.com/sirupsen/logrus"
)

const foursquareBaseURL = "https://places-api.foursquare.com/places/search"
const foursquareAPIVersion = "2025-06-17"

// activityToQuery maps activity_type to a search query string.
func activityToQuery(activityType string) string {
	switch activityType {
	case "coffee":
		return "coffee shop"
	case "beer":
		return "brewery"
	case "pub":
		return "pub"
	case "bar":
		return "bar"
	case "cocktail":
		return "cocktail bar"
	case "restaurant", "food":
		return "restaurant"
	case "wine":
		return "wine bar"
	case "pizza":
		return "pizza"
	default:
		return activityType
	}
}

// Foursquare API response structs.
type fsqResponse struct {
	Results []fsqPlace `json:"results"`
}

type fsqPlace struct {
	FsqPlaceID string      `json:"fsq_place_id"`
	Name       string      `json:"name"`
	Latitude   float64     `json:"latitude"`
	Longitude  float64     `json:"longitude"`
	Location   fsqLocation `json:"location"`
	Distance   int         `json:"distance"`
}

type fsqLocation struct {
	FormattedAddress string `json:"formatted_address"`
}

// Place is the normalized place representation returned to the API consumer.
type Place struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Address string            `json:"address"`
	Lat     float64           `json:"lat"`
	Lng     float64           `json:"lng"`
	Tags    map[string]string `json:"tags"`
}

// FoursquareProvider implements PlaceProvider using the Foursquare Places API.
type FoursquareProvider struct{}

// SearchPlaces queries Foursquare for places near the given coordinates.
func (FoursquareProvider) SearchPlaces(lat, lng float64, activityType, adjective string, excludeChains bool, radiusKm float64, maxResults int) ([]Place, error) {
	baseQuery := activityToQuery(activityType)
	query := baseQuery
	if adjective != "" {
		query = adjective + " " + baseQuery
	}
	radiusM := int(radiusKm * 1000)

	limit := maxResults
	if limit > 50 {
		limit = 50
	}

	params := url.Values{}
	params.Set("ll", fmt.Sprintf("%.6f,%.6f", lat, lng))
	params.Set("radius", strconv.Itoa(radiusM))
	params.Set("query", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("sort", "RATING")
	if excludeChains {
		params.Set("exclude_all_chains", "true")
	}
	params.Set("fields", "fsq_place_id,name,latitude,longitude,location,distance")

	req, err := http.NewRequest("GET", foursquareBaseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating foursquare request: %w", err)
	}
	req.URL.RawQuery = params.Encode()
	req.Header.Set("Authorization", "Bearer "+FoursquareAPIKey)
	req.Header.Set("X-Places-Api-Version", foursquareAPIVersion)
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		log.WithError(err).Error("foursquare HTTP request failed")
		return nil, fmt.Errorf("calling foursquare: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithFields(log.Fields{"status": resp.StatusCode, "error": err}).Error("reading foursquare body failed")
		return nil, fmt.Errorf("reading foursquare response: %w", err)
	}

	log.WithFields(log.Fields{"status": resp.StatusCode, "body_len": len(body)}).Debug("foursquare response")

	if resp.StatusCode != http.StatusOK {
		log.WithFields(log.Fields{"status": resp.StatusCode, "body": string(body)}).Error("foursquare non-200")
		return nil, fmt.Errorf("foursquare returned status %d: %s", resp.StatusCode, string(body))
	}

	var fsqResp fsqResponse
	if err := json.Unmarshal(body, &fsqResp); err != nil {
		return nil, fmt.Errorf("parsing foursquare response: %w", err)
	}

	places := make([]Place, 0, len(fsqResp.Results))
	for _, p := range fsqResp.Results {
		if p.Name == "" || (p.Latitude == 0 && p.Longitude == 0) {
			continue
		}
		places = append(places, Place{
			ID:      p.FsqPlaceID,
			Name:    p.Name,
			Address: p.Location.FormattedAddress,
			Lat:     p.Latitude,
			Lng:     p.Longitude,
			Tags:    map[string]string{"distance": strconv.Itoa(p.Distance)},
		})
	}
	return places, nil
}

// SearchPlaces is a backward-compat shim — handlers call this directly.
// To swap providers, replace FoursquareProvider{} with another PlaceProvider.
func SearchPlaces(lat, lng float64, activityType, adjective string, excludeChains bool, radiusKm float64, limit int) ([]Place, error) {
	return FoursquareProvider{}.SearchPlaces(lat, lng, activityType, adjective, excludeChains, radiusKm, limit)
}

package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	log "github.com/sirupsen/logrus"
)

const hereGeocodeURL = "https://geocode.search.hereapi.com/v1/geocode"
const hereAutocompleteURL = "https://autocomplete.search.hereapi.com/v1/autocomplete"

type hereResponse struct {
	Items []hereItem `json:"items"`
}

type hereItem struct {
	Title    string       `json:"title"`
	Position herePosition `json:"position"`
}

type herePosition struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// GeocodeResponse is the processed response returned to the caller.
type GeocodeResponse struct {
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	DisplayName string  `json:"display_name"`
}

// hereAutocompleteResponse is the raw response shape from the HERE Autocomplete API.
type hereAutocompleteResponse struct {
	Items []hereAutocompleteItem `json:"items"`
}

type hereAutocompleteItem struct {
	Title string `json:"title"`
}

// HEREProvider implements GeocodeProvider using the HERE Maps API.
type HEREProvider struct{}

// Autocomplete queries the HERE Autocomplete API and returns a list of place title suggestions.
func (HEREProvider) Autocomplete(query string) ([]string, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("apiKey", HEREAPIKey)
	params.Set("limit", "5")

	req, err := http.NewRequest(http.MethodGet, hereAutocompleteURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("building here autocomplete request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		log.WithError(err).Error("here autocomplete request failed")
		return nil, fmt.Errorf("calling here autocomplete: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading here autocomplete response: %w", err)
	}

	log.WithFields(log.Fields{"status": resp.StatusCode, "body_len": len(body)}).Debug("here autocomplete response")

	if resp.StatusCode != http.StatusOK {
		log.WithFields(log.Fields{"status": resp.StatusCode, "body": string(body)}).Error("here autocomplete non-200")
		return nil, fmt.Errorf("here autocomplete returned status %d: %s", resp.StatusCode, string(body))
	}

	var result hereAutocompleteResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing here autocomplete response: %w", err)
	}

	suggestions := make([]string, 0, len(result.Items))
	for _, item := range result.Items {
		suggestions = append(suggestions, item.Title)
	}
	return suggestions, nil
}

// Geocode queries the HERE Geocoding API for the given address and returns the top result.
func (HEREProvider) Geocode(query string) (*GeocodeResponse, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("apiKey", HEREAPIKey)
	params.Set("limit", "1")

	req, err := http.NewRequest(http.MethodGet, hereGeocodeURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("building here request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		log.WithError(err).Error("here geocode request failed")
		return nil, fmt.Errorf("calling here geocode: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading here response: %w", err)
	}

	log.WithFields(log.Fields{"status": resp.StatusCode, "body_len": len(body)}).Debug("here geocode response")

	if resp.StatusCode != http.StatusOK {
		log.WithFields(log.Fields{"status": resp.StatusCode, "body": string(body)}).Error("here geocode non-200")
		return nil, fmt.Errorf("here geocode returned status %d: %s", resp.StatusCode, string(body))
	}

	var result hereResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing here response: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("no results found for query: %q", query)
	}

	item := result.Items[0]
	return &GeocodeResponse{
		Lat:         item.Position.Lat,
		Lng:         item.Position.Lng,
		DisplayName: item.Title,
	}, nil
}

// Geocode is a backward-compat shim — handlers call this directly.
// To swap providers, replace HEREProvider{} with another GeocodeProvider.
func Geocode(query string) (*GeocodeResponse, error) {
	return HEREProvider{}.Geocode(query)
}

// Autocomplete is a backward-compat shim — handlers call this directly.
// To swap providers, replace HEREProvider{} with another GeocodeProvider.
func Autocomplete(query string) ([]string, error) {
	return HEREProvider{}.Autocomplete(query)
}

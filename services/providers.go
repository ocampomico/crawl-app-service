package services

// PlaceProvider is the interface for any place search backend.
type PlaceProvider interface {
	SearchPlaces(lat, lng float64, activityType, adjective string, excludeChains bool, radiusKm float64, limit int) ([]Place, error)
}

// GeocodeProvider is the interface for any geocoding + autocomplete backend.
type GeocodeProvider interface {
	Geocode(query string) (*GeocodeResponse, error)
	Autocomplete(query string) ([]string, error)
}

// Reranker is the interface for any AI reranking backend.
type Reranker interface {
	Rerank(places []Place, activityType, adjective string, maxResults int) ([]Place, error)
}

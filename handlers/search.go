package handlers

import (
	"net/http"

	"crawl-app-service/services"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// SearchRequest is the expected JSON body for POST /api/search.
type SearchRequest struct {
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
	ActivityType  string  `json:"activity_type"`
	Adjective     string  `json:"adjective"`
	ExcludeChains *bool   `json:"exclude_chains"`
	MaxResults    int     `json:"max_results"`
	RadiusKm      float64 `json:"radius_km"`
}

// SearchResponse is the JSON body returned by POST /api/search.
type SearchResponse struct {
	Places     []services.Place       `json:"places"`
	Center     map[string]float64     `json:"center"`
	RouteOrder []int                  `json:"route_order"`
}

// Search handles POST /api/search.
func Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	// Apply sensible defaults.
	if req.MaxResults <= 0 {
		req.MaxResults = 10
	}
	if req.RadiusKm <= 0 {
		req.RadiusKm = 5.0
	}
	if req.ActivityType == "" {
		req.ActivityType = "coffee"
	}

	log.WithFields(log.Fields{
		"lat":           req.Lat,
		"lng":           req.Lng,
		"activity_type": req.ActivityType,
		"max_results":   req.MaxResults,
		"radius_km":     req.RadiusKm,
	}).Info("search request")

	excludeChains := true
	if req.ExcludeChains != nil {
		excludeChains = *req.ExcludeChains
	}

	places, err := services.SearchPlaces(req.Lat, req.Lng, req.ActivityType, req.Adjective, excludeChains, req.RadiusKm, 50)
	if err != nil {
		log.WithError(err).Error("foursquare search failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "upstream search failed: " + err.Error()})
		return
	}

	// Deduplicate by normalized name — keep first occurrence (highest popularity).
	places = services.DeduplicateByName(places)
	log.WithField("count", len(places)).Debug("places after dedup")

	places, err = services.RerankPlaces(places, req.ActivityType, req.Adjective, req.MaxResults)
	if err != nil {
		log.WithError(err).Error("gemini rerank failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "rerank failed: " + err.Error()})
		return
	}
	log.WithField("count", len(places)).Info("search results after rerank")

	// Build coordinates slice for TSP.
	coords := make([]services.LatLng, len(places))
	for i, p := range places {
		coords[i] = services.LatLng{Lat: p.Lat, Lng: p.Lng}
	}

	origin := services.LatLng{Lat: req.Lat, Lng: req.Lng}
	routeOrder := services.NearestNeighborTSP(origin, coords)

	// Ensure places is never null in JSON.
	if places == nil {
		places = []services.Place{}
	}
	if routeOrder == nil {
		routeOrder = []int{}
	}

	resp := SearchResponse{
		Places: places,
		Center: map[string]float64{
			"lat": req.Lat,
			"lng": req.Lng,
		},
		RouteOrder: routeOrder,
	}

	c.JSON(http.StatusOK, resp)
}

package services

import (
	"net/http"
	"time"
)

// httpClient is the shared HTTP client for all outbound service calls.
// All three upstream integrations (HERE, Foursquare, Open-Meteo) use the same 10-second timeout.
var httpClient = &http.Client{Timeout: 10 * time.Second}

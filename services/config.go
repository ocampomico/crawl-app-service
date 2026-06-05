package services

import "os"

// API keys are read from environment variables. The hardcoded fallbacks exist
// for local dev convenience only — set the env vars in any real deployment.
var (
	HEREAPIKey       = getEnv("HERE_API_KEY", "")
	FoursquareAPIKey = getEnv("FOURSQUARE_API_KEY", "")
	GeminiAPIKey     = getEnv("GEMINI_API_KEY", "")
)

// getEnv returns the env var value if set and non-empty, otherwise fallback.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

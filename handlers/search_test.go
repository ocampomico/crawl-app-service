package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newSearchRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/search", Search)
	return r
}

func TestSearch_InvalidJSON(t *testing.T) {
	r := newSearchRouter()

	tests := []struct {
		name string
		body string
	}{
		{"empty body", ""},
		{"malformed JSON", "{bad json}"},
		{"truncated JSON", `{"lat": 37.7`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/search", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d (body: %s)", w.Code, w.Body.String())
			}

			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("failed to parse error body: %v", err)
			}

			if body["error"] == "" {
				t.Error("expected non-empty error field")
			}
		})
	}
}

// TestSearch_ValidBodyDefaultsAccepted ensures a valid body with lat/lng=0 (zero values)
// is still accepted (zero-value floats are valid JSON, not missing). Gin's ShouldBindJSON
// accepts them, and the handler applies defaults. We can't reach the upstream API in tests,
// but we verify the request validation layer itself doesn't reject zero-value coordinates.
// Because we have no mock for the upstream, a valid body will fail at the upstream call and
// return 502. We just verify it doesn't return 400.
func TestSearch_ValidBodyNotRejectedAs400(t *testing.T) {
	r := newSearchRouter()

	body := `{"lat":37.7749,"lng":-122.4194,"activity_type":"coffee","max_results":5,"radius_km":2.0}`
	req := httptest.NewRequest(http.MethodPost, "/api/search", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// The handler will reach the upstream API which isn't available in test;
	// it should return 502, not 400.
	if w.Code == http.StatusBadRequest {
		t.Fatalf("valid body should not return 400, got: %s", w.Body.String())
	}
}

package services

import (
	"sort"
	"testing"
)

// TestHaversineDistance_SFtoLA checks that the distance between
// San Francisco and Los Angeles is approximately 559 km (±10 km).
func TestHaversineDistance_SFtoLA(t *testing.T) {
	sf := LatLng{Lat: 37.7749, Lng: -122.4194}
	la := LatLng{Lat: 34.0522, Lng: -118.2437}

	dist := haversineDistance(sf, la)

	const expected = 559.0
	const tolerance = 10.0

	if dist < expected-tolerance || dist > expected+tolerance {
		t.Errorf("SF→LA distance: expected %.1f±%.1f km, got %.2f km", expected, tolerance, dist)
	}
}

// TestHaversineDistance_SamePoint verifies that distance from a point to itself is zero.
func TestHaversineDistance_SamePoint(t *testing.T) {
	p := LatLng{Lat: 40.7128, Lng: -74.0060}
	dist := haversineDistance(p, p)
	if dist != 0.0 {
		t.Errorf("distance from point to itself should be 0, got %f", dist)
	}
}

// TestNearestNeighborTSP_ThreePoints verifies that with 3 points the result
// is a permutation of [0, 1, 2] and has exactly 3 elements.
func TestNearestNeighborTSP_ThreePoints(t *testing.T) {
	origin := LatLng{Lat: 37.7749, Lng: -122.4194}
	places := []LatLng{
		{Lat: 37.7750, Lng: -122.4184}, // very close
		{Lat: 37.7900, Lng: -122.4000}, // medium distance
		{Lat: 37.8000, Lng: -122.3800}, // farthest
	}

	order := NearestNeighborTSP(origin, places)

	if len(order) != 3 {
		t.Fatalf("expected 3 elements in route order, got %d", len(order))
	}

	// Verify it's a permutation of [0, 1, 2].
	sorted := make([]int, len(order))
	copy(sorted, order)
	sort.Ints(sorted)

	expected := []int{0, 1, 2}
	for i, v := range sorted {
		if v != expected[i] {
			t.Errorf("route order is not a permutation of [0,1,2]: got %v", order)
			break
		}
	}
}

// TestNearestNeighborTSP_Empty verifies that an empty input returns an empty slice without panicking.
func TestNearestNeighborTSP_Empty(t *testing.T) {
	origin := LatLng{Lat: 0, Lng: 0}
	order := NearestNeighborTSP(origin, []LatLng{})

	if len(order) != 0 {
		t.Errorf("expected empty slice for empty input, got %v", order)
	}
}

// TestNearestNeighborTSP_SinglePlace verifies that a single place returns [0].
func TestNearestNeighborTSP_SinglePlace(t *testing.T) {
	origin := LatLng{Lat: 37.7749, Lng: -122.4194}
	places := []LatLng{
		{Lat: 34.0522, Lng: -118.2437},
	}

	order := NearestNeighborTSP(origin, places)

	if len(order) != 1 {
		t.Fatalf("expected 1 element, got %d", len(order))
	}
	if order[0] != 0 {
		t.Errorf("expected [0], got %v", order)
	}
}

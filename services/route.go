package services

import "math"

// LatLng is a simple geographic coordinate.
type LatLng struct {
	Lat float64
	Lng float64
}

// haversineDistance returns the distance in kilometers between two coordinates.
func haversineDistance(a, b LatLng) float64 {
	const earthRadiusKm = 6371.0

	dLat := degreesToRadians(b.Lat - a.Lat)
	dLng := degreesToRadians(b.Lng - a.Lng)

	aLat := degreesToRadians(a.Lat)
	bLat := degreesToRadians(b.Lat)

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(aLat)*math.Cos(bLat)*math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
	return earthRadiusKm * c
}

func degreesToRadians(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// NearestNeighborTSP computes a visit order using the nearest-neighbor heuristic.
// It starts from the given origin and greedily picks the closest unvisited place.
// Returns a slice of indices into the places slice.
func NearestNeighborTSP(origin LatLng, places []LatLng) []int {
	n := len(places)
	if n == 0 {
		return []int{}
	}

	visited := make([]bool, n)
	order := make([]int, 0, n)
	current := origin

	for len(order) < n {
		bestIdx := -1
		bestDist := math.MaxFloat64

		for i, p := range places {
			if visited[i] {
				continue
			}
			d := haversineDistance(current, p)
			if d < bestDist {
				bestDist = d
				bestIdx = i
			}
		}

		visited[bestIdx] = true
		order = append(order, bestIdx)
		current = places[bestIdx]
	}

	return order
}

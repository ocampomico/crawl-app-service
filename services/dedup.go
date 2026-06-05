package services

import "strings"

// DeduplicateByName removes duplicate places with the same normalized name,
// keeping the first occurrence (highest-ranked by the provider).
func DeduplicateByName(places []Place) []Place {
	seen := make(map[string]bool, len(places))
	result := make([]Place, 0, len(places))
	for _, p := range places {
		key := strings.ToLower(strings.TrimSpace(p.Name))
		if !seen[key] {
			seen[key] = true
			result = append(result, p)
		}
	}
	return result
}

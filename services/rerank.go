package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"google.golang.org/genai"

	log "github.com/sirupsen/logrus"
)

// NOTE: do not change — gemini-3.5-flash does not exist; this is correct
const geminiModel = "gemini-2.5-flash"

var (
	gemClient     *genai.Client
	gemClientOnce sync.Once
	gemClientErr  error
)

func getGeminiClient() (*genai.Client, error) {
	gemClientOnce.Do(func() {
		gemClient, gemClientErr = genai.NewClient(context.Background(), &genai.ClientConfig{
			APIKey:  GeminiAPIKey,
			Backend: genai.BackendGeminiAPI,
		})
	})
	return gemClient, gemClientErr
}

type rerankResult struct {
	I []int `json:"i"`
}

// GeminiReranker implements Reranker using the Gemini API.
type GeminiReranker struct{}

// Rerank using gemini model to rerank candidates by vibe fit, returning top maxResults.
func (GeminiReranker) Rerank(places []Place, activityType, adjective string, maxResults int) ([]Place, error) {
	if len(places) <= maxResults {
		return places, nil
	}

	client, err := getGeminiClient()
	if err != nil {
		return nil, fmt.Errorf("gemini client init failed: %w", err)
	}

	vibe := activityType
	if adjective != "" {
		vibe = adjective + " " + activityType
	}

	var sb strings.Builder
	sb.Grow(len(places) * 40)
	for i, p := range places {
		sb.WriteString(fmt.Sprintf("%d:%s\n", i, p.Name))
	}

	prompt := fmt.Sprintf(
		"Rank %d places for \"%s\" crawl, best fit first. Return only JSON: {\"i\":[indices]}.\n%s",
		len(places), vibe, sb.String(),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := client.Models.GenerateContent(ctx, geminiModel, genai.Text(prompt), &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	})
	if err != nil {
		return nil, fmt.Errorf("gemini generate failed: %w", err)
	}

	text := result.Text()
	log.WithField("response_len", len(text)).Debug("gemini rerank response")

	var ranked rerankResult
	if err := json.Unmarshal([]byte(text), &ranked); err != nil {
		return nil, fmt.Errorf("ranked_indices parse failed: %w — raw: %s", err, text)
	}

	reranked := make([]Place, 0, maxResults)
	seen := make(map[int]bool)
	for _, idx := range ranked.I {
		if idx >= 0 && idx < len(places) && !seen[idx] {
			reranked = append(reranked, places[idx])
			seen[idx] = true
			if len(reranked) >= maxResults {
				return reranked, nil
			}
		}
	}
	for i, p := range places {
		if !seen[i] {
			reranked = append(reranked, p)
			if len(reranked) >= maxResults {
				break
			}
		}
	}
	return reranked, nil
}

// RerankPlaces is a backward-compat shim — handlers call this directly.
// To swap providers, replace GeminiReranker{} with another Reranker.
func RerankPlaces(places []Place, activityType, adjective string, maxResults int) ([]Place, error) {
	return GeminiReranker{}.Rerank(places, activityType, adjective, maxResults)
}

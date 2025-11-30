package ai

import (
	"context"

	"github.com/peak-stride/ai/internal/agents"
	"github.com/peak-stride/ai/internal/tools"

	"google.golang.org/adk/agent"
)

// NewAgent creates a new OrchestratorAgent with all its dependencies.
func NewAgent(ctx context.Context) (agent.Agent, error) {
	return agents.NewOrchestratorAgent(ctx)
}

// WithStravaAccessToken is a helper to safely inject the strava access_token into the context.
func WithStravaAccessToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tools.StravaAccessTokenKey, token)
}

// WithGeminiAPIKey is a helper to safely inject the gemini api_key into the context.
func WithGeminiAPIKey(ctx context.Context, apiKey string) context.Context {
	return context.WithValue(ctx, agents.GeminiAPIKeyKey, apiKey)
}

// WithGeminiModel is a helper to safely inject the gemini model name into the context.
func WithGeminiModel(ctx context.Context, model string) context.Context {
	return context.WithValue(ctx, agents.GeminiModelKey, model)
}

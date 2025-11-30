package agents

import (
	"context"
	"fmt"

	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/genai"
)

// ContextKey is a type for context keys to avoid collisions.
type ContextKey string

const (
	// GeminiAPIKeyKey is the context key for the Gemini API key.
	GeminiAPIKeyKey ContextKey = "GEMINI_API_KEY"
	// GeminiModelKey is the context key for the Gemini model name.
	GeminiModelKey ContextKey = "GEMINI_MODEL"
)

// NewGeminiModelFromContext creates a new Gemini model using the API key and model name from context.
func NewGeminiModelFromContext(ctx context.Context) (model.LLM, error) {
	apiKey, err := getGeminiAPIKey(ctx)
	if err != nil {
		return nil, err
	}

	modelName, err := getGeminiModel(ctx)
	if err != nil {
		return nil, err
	}

	llm, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini.NewModel: %w", err)
	}

	return llm, nil
}

// getGeminiAPIKey extracts the Gemini API key from the context.
func getGeminiAPIKey(ctx context.Context) (string, error) {
	val := ctx.Value(GeminiAPIKeyKey)
	apiKey, ok := val.(string)
	if !ok || apiKey == "" {
		return "", fmt.Errorf("gemini API key not found in context")
	}
	return apiKey, nil
}

// getGeminiModel extracts the Gemini model name from the context.
func getGeminiModel(ctx context.Context) (string, error) {
	val := ctx.Value(GeminiModelKey)
	model, ok := val.(string)
	if !ok || model == "" {
		return "", fmt.Errorf("gemini model not found in context")
	}
	return model, nil
}


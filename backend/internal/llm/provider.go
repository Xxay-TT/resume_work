package llm

import (
	"context"
	"encoding/json"
)

type GenerateRequest struct {
	TaskID             string
	PromptType         string
	SystemPrompt       string
	UserPrompt         string
	Temperature        float64
	ResponseFormatJSON bool
}

type GenerateResponse struct {
	Content       string
	Provider      string
	Model         string
	RequestJSON   json.RawMessage
	ResponseJSON  json.RawMessage
	TokenUsage    json.RawMessage
	LatencyMillis int64
}

type Provider interface {
	Generate(ctx context.Context, request GenerateRequest) (*GenerateResponse, error)
}

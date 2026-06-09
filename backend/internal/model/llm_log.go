package model

import (
	"encoding/json"
	"time"
)

type LLMLog struct {
	ID             string
	TaskID         string
	Provider       string
	Model          string
	PromptType     string
	RequestJSON    json.RawMessage
	ResponseJSON   json.RawMessage
	LatencyMS      int64
	TokenUsageJSON json.RawMessage
	CreatedAt      time.Time
}

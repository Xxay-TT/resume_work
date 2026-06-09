package repository

import (
	"context"

	"resume-agent/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LLMLogRepository struct {
	db *pgxpool.Pool
}

func NewLLMLogRepository(db *pgxpool.Pool) *LLMLogRepository {
	return &LLMLogRepository{db: db}
}

func (r *LLMLogRepository) Create(ctx context.Context, logEntry *model.LLMLog) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO llm_logs (
			id, task_id, provider, model, prompt_type, request_json,
			response_json, latency_ms, token_usage_json, created_at
		)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6::jsonb, $7::jsonb, $8, $9::jsonb, now())
	`, logEntry.ID, logEntry.TaskID, logEntry.Provider, logEntry.Model, logEntry.PromptType,
		rawJSONOrNil(logEntry.RequestJSON), rawJSONOrNil(logEntry.ResponseJSON), logEntry.LatencyMS, rawJSONOrNil(logEntry.TokenUsageJSON))
	return err
}

func rawJSONOrNil(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}

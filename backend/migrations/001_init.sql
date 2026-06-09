CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS analysis_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    resume_text TEXT NOT NULL,
    job_description TEXT NOT NULL,
    language TEXT NOT NULL CHECK (language IN ('zh', 'en')),
    goals TEXT[] NOT NULL DEFAULT '{}',
    result_json JSONB,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_analysis_tasks_status_created_at
    ON analysis_tasks (status, created_at DESC);

CREATE TABLE IF NOT EXISTS llm_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES analysis_tasks(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    model TEXT NOT NULL DEFAULT '',
    prompt_type TEXT NOT NULL,
    request_json JSONB,
    response_json JSONB,
    latency_ms BIGINT NOT NULL DEFAULT 0,
    token_usage_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_llm_logs_task_id_created_at
    ON llm_logs (task_id, created_at);

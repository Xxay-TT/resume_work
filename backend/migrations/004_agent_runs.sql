ALTER TABLE analysis_tasks
    ADD COLUMN IF NOT EXISTS run_type TEXT NOT NULL DEFAULT 'analysis',
    ADD COLUMN IF NOT EXISTS resume_id UUID REFERENCES resumes(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS base_version_id UUID REFERENCES resume_versions(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS target_jd_ids TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS generated_version_ids TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS questions_json JSONB NOT NULL DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS answers_json JSONB NOT NULL DEFAULT '[]';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'analysis_tasks_run_type_check'
    ) THEN
        ALTER TABLE analysis_tasks
            ADD CONSTRAINT analysis_tasks_run_type_check
            CHECK (run_type IN ('analysis', 'ats', 'export', 'material'));
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_analysis_tasks_run_type_created_at
    ON analysis_tasks (run_type, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_analysis_tasks_resume_id_created_at
    ON analysis_tasks (resume_id, created_at DESC);

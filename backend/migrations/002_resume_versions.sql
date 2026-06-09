CREATE TABLE IF NOT EXISTS job_descriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL DEFAULT '',
    company TEXT NOT NULL DEFAULT '',
    raw_text TEXT NOT NULL,
    parsed_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS resumes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id TEXT,
    title TEXT NOT NULL,
    source_type TEXT NOT NULL DEFAULT 'text',
    original_text TEXT NOT NULL DEFAULT '',
    current_version_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS resume_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resume_id UUID NOT NULL REFERENCES resumes(id) ON DELETE CASCADE,
    version_name TEXT NOT NULL,
    target_role TEXT NOT NULL DEFAULT '',
    target_company TEXT NOT NULL DEFAULT '',
    job_description_id UUID REFERENCES job_descriptions(id) ON DELETE SET NULL,
    analysis_task_id UUID REFERENCES analysis_tasks(id) ON DELETE SET NULL,
    match_score NUMERIC(5,2) NOT NULL DEFAULT 0,
    content_json JSONB NOT NULL,
    content_markdown TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_resumes_current_version'
    ) THEN
        ALTER TABLE resumes
            ADD CONSTRAINT fk_resumes_current_version
            FOREIGN KEY (current_version_id)
            REFERENCES resume_versions(id)
            ON DELETE SET NULL;
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_resumes_user_id_created_at
    ON resumes (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_resume_versions_resume_id_created_at
    ON resume_versions (resume_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_resume_versions_analysis_task_id
    ON resume_versions (analysis_task_id);

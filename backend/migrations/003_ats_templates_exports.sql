CREATE TABLE IF NOT EXISTS ats_checks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resume_version_id UUID NOT NULL REFERENCES resume_versions(id) ON DELETE CASCADE,
    job_description_id UUID REFERENCES job_descriptions(id) ON DELETE SET NULL,
    score NUMERIC(5,2) NOT NULL DEFAULT 0,
    result_json JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ats_checks_resume_version_created_at
    ON ats_checks (resume_version_id, created_at DESC);

CREATE TABLE IF NOT EXISTS resume_templates (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    language TEXT NOT NULL DEFAULT 'zh',
    ats_friendly BOOLEAN NOT NULL DEFAULT true,
    supported_formats TEXT[] NOT NULL DEFAULT '{}',
    template_config_json JSONB NOT NULL DEFAULT '{}',
    preview_image_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO resume_templates (
    id, name, description, language, ats_friendly, supported_formats, template_config_json, preview_image_url
) VALUES
(
    'ats-simple',
    'ATS Simple',
    'ATS friendly single-column resume template for Chinese and English resumes.',
    'both',
    true,
    ARRAY['html','pdf','docx'],
    '{"layout":"single-column","accentColor":"#1f2937","font":"system","riskLevel":"low"}'::jsonb,
    ''
),
(
    'tech-modern',
    'Tech Modern',
    'Technical role template that highlights skills, projects, and measurable engineering impact.',
    'both',
    true,
    ARRAY['html','pdf','docx'],
    '{"layout":"single-column","accentColor":"#2563eb","font":"system","riskLevel":"low","emphasis":"projects"}'::jsonb,
    ''
),
(
    'business-clean',
    'Business Clean',
    'Clean business and operations template focused on experience and outcomes.',
    'both',
    true,
    ARRAY['html','pdf','docx'],
    '{"layout":"single-column","accentColor":"#047857","font":"system","riskLevel":"low","emphasis":"experience"}'::jsonb,
    ''
)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    language = EXCLUDED.language,
    ats_friendly = EXCLUDED.ats_friendly,
    supported_formats = EXCLUDED.supported_formats,
    template_config_json = EXCLUDED.template_config_json,
    preview_image_url = EXCLUDED.preview_image_url,
    updated_at = now();

CREATE TABLE IF NOT EXISTS export_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resume_version_id UUID NOT NULL REFERENCES resume_versions(id) ON DELETE CASCADE,
    template_id TEXT NOT NULL REFERENCES resume_templates(id) ON DELETE RESTRICT,
    format TEXT NOT NULL CHECK (format IN ('pdf', 'docx')),
    file_name TEXT NOT NULL,
    file_path TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('pending', 'completed', 'failed')),
    error_message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_export_files_resume_version_created_at
    ON export_files (resume_version_id, created_at DESC);

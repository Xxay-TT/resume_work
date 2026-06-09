# Resume Optimization Agent Backend

Go + Gin modular-monolith MVP for resume/JD analysis. It supports synchronous analysis, asynchronous task creation, SSE progress streaming, PostgreSQL persistence, Redis event fanout/history, and an OpenAI-compatible LLM provider.

## Features

- Submit resume text and target JD.
- Create persisted analysis tasks.
- Run a six-step LLM agent:
  - JD parsing
  - Resume parsing
  - Match analysis
  - Keyword gap analysis
  - Section-level optimization
  - Final Markdown resume generation
- Return structured frontend-friendly JSON.
- Stream progress with SSE.
- Store task input, output, status, errors, and LLM call logs.

## Quick Start

```powershell
cd backend
Copy-Item .env.example .env
# Edit .env and set OPENAI_API_KEY
docker compose up -d
go mod tidy
go run ./cmd/api
```

PostgreSQL runs on `localhost:5432`, Redis runs on `localhost:6379`, and the API defaults to `http://localhost:8080`.

The first `docker compose up -d` initializes tables from all SQL files under `migrations/` in filename order. If you already have an old Postgres volume, run any new migration files manually in order:

```powershell
Get-Content .\migrations\002_resume_versions.sql | docker compose exec -T postgres psql -U resume_agent -d resume_agent
Get-Content .\migrations\003_ats_templates_exports.sql | docker compose exec -T postgres psql -U resume_agent -d resume_agent
Get-Content .\migrations\004_agent_runs.sql | docker compose exec -T postgres psql -U resume_agent -d resume_agent
```

## Configuration

Environment variables are loaded from `.env`.

| Name | Description |
| --- | --- |
| `APP_ENV` | `local` enables Gin debug mode. |
| `APP_PORT` | API port. |
| `DATABASE_URL` | PostgreSQL connection string. |
| `REDIS_URL` | Redis URL. |
| `OPENAI_API_KEY` | API key for OpenAI or compatible provider. |
| `OPENAI_BASE_URL` | Base URL ending in `/v1`. |
| `OPENAI_MODEL` | Chat model name. |
| `REQUEST_MAX_BYTES` | Max request body size. Default 1 MiB. |
| `LLM_TIMEOUT_SECONDS` | HTTP timeout for each LLM call. |

## API

### Health

```bash
curl http://localhost:8080/healthz
```

## Resume Documents And Versions

Stage 2 adds structured resume documents and version management. These APIs are additive and do not remove any Stage 1 analysis endpoints.

### Create Resume

```bash
curl -X POST http://localhost:8080/api/v1/resumes \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Backend Engineer Resume",
    "sourceType": "text",
    "originalText": "Original resume text",
    "contentJson": {
      "basic": {"name": "Jane Doe", "email": "jane@example.com"},
      "summary": "Backend engineer focused on Go services.",
      "skills": [{"category": "Backend", "items": ["Go", "Gin", "PostgreSQL"]}],
      "experiences": [],
      "projects": [],
      "education": []
    }
  }'
```

### Get Resume

```bash
curl http://localhost:8080/api/v1/resumes/{resumeId}
```

### List Versions

```bash
curl http://localhost:8080/api/v1/resumes/{resumeId}/versions
```

### Create Version

```bash
curl -X POST http://localhost:8080/api/v1/resumes/{resumeId}/versions \
  -H "Content-Type: application/json" \
  -d '{
    "versionName": "Go Backend Version",
    "targetRole": "Go Backend Engineer",
    "targetCompany": "Example Inc",
    "matchScore": 86,
    "contentJson": {
      "basic": {"name": "Jane Doe"},
      "summary": "Backend engineer focused on Go APIs.",
      "skills": [{"category": "Backend", "items": ["Go", "Gin", "Redis"]}],
      "experiences": [],
      "projects": [],
      "education": []
    }
  }'
```

### Get, Update, Duplicate, Set Current

```bash
curl http://localhost:8080/api/v1/resume-versions/{versionId}

curl -X PUT http://localhost:8080/api/v1/resume-versions/{versionId} \
  -H "Content-Type: application/json" \
  -d '{
    "versionName": "Edited Version",
    "targetRole": "Go Backend Engineer",
    "contentJson": {
      "basic": {"name": "Jane Doe"},
      "summary": "Edited summary.",
      "skills": [],
      "experiences": [],
      "projects": [],
      "education": []
    }
  }'

curl -X POST http://localhost:8080/api/v1/resume-versions/{versionId}/duplicate \
  -H "Content-Type: application/json" \
  -d '{"versionName": "Copy for another JD"}'

curl -X POST http://localhost:8080/api/v1/resume-versions/{versionId}/set-current
```

### Render Markdown

```bash
curl -X POST http://localhost:8080/api/v1/resume-versions/render-markdown \
  -H "Content-Type: application/json" \
  -d '{
    "basic": {"name": "Jane Doe", "email": "jane@example.com"},
    "summary": "Backend engineer focused on Go services.",
    "skills": [{"category": "Backend", "items": ["Go", "Gin", "PostgreSQL"]}],
    "experiences": [],
    "projects": [],
    "education": []
  }'
```

### Adopt Analysis Result

After an analysis task is completed, convert the analysis result into a structured resume document and initial optimized version:

```bash
curl -X POST http://localhost:8080/api/v1/analysis/{taskId}/adopt \
  -H "Content-Type: application/json" \
  -d '{
    "resumeTitle": "AI Agent Backend Resume",
    "versionName": "JD Optimized Version",
    "targetRole": "AI Agent Engineer",
    "targetCompany": "Example Inc"
  }'
```

Response:

```json
{
  "resumeId": "uuid",
  "versionId": "uuid"
}
```

## ATS, Templates, And Exports

Stage 3 adds rule-based ATS checks, built-in resume templates, HTML preview, and local PDF/DOCX exports. ATS checks do not require an LLM.

### ATS Check

```bash
curl -X POST http://localhost:8080/api/v1/ats/check \
  -H "Content-Type: application/json" \
  -d '{
    "resumeVersionId": "version_id",
    "templateId": "ats-simple"
  }'
```

If the resume version has an associated `jobDescriptionId`, ATS uses JD keywords. Otherwise it falls back to generic resume-content checks.

```bash
curl http://localhost:8080/api/v1/ats/checks/{checkId}
```

### Templates

Built-in templates:

- `ats-simple`: ATS-friendly single-column template.
- `tech-modern`: technical role template emphasizing skills and projects.
- `business-clean`: business/operations template emphasizing experience and outcomes.

```bash
curl http://localhost:8080/api/v1/resume-templates
curl http://localhost:8080/api/v1/resume-templates/ats-simple
```

### HTML Preview And Apply Template

```bash
curl "http://localhost:8080/api/v1/resume-versions/{versionId}/preview?templateId=ats-simple"

curl -X POST http://localhost:8080/api/v1/resume-versions/{versionId}/apply-template \
  -H "Content-Type: application/json" \
  -d '{"templateId": "tech-modern"}'
```

Both APIs return:

```json
{
  "versionId": "version_id",
  "templateId": "ats-simple",
  "html": "<html>...</html>"
}
```

### Export PDF / DOCX

Exports are generated synchronously in this MVP and stored under `storage/exports`. Each export is recorded in `export_files`.

```bash
curl -X POST http://localhost:8080/api/v1/exports \
  -H "Content-Type: application/json" \
  -d '{
    "resumeVersionId": "version_id",
    "templateId": "ats-simple",
    "format": "pdf"
  }'
```

Response:

```json
{
  "exportId": "export_id",
  "status": "completed",
  "downloadUrl": "/api/v1/exports/export_id/download"
}
```

```bash
curl http://localhost:8080/api/v1/exports/{exportId}
curl -L -o resume.pdf http://localhost:8080/api/v1/exports/{exportId}/download
curl http://localhost:8080/api/v1/resume-versions/{versionId}/exports
```

PDF generation uses a pure Go PDF writer. On Windows it attempts to embed a local CJK font from `C:\Windows\Fonts` for Chinese text. DOCX generation uses a minimal Office Open XML package and requires no external binary.

### Start Async Analysis

```bash
curl -X POST http://localhost:8080/api/v1/analysis/start \
  -H "Content-Type: application/json" \
  -d '{
    "resumeText": "Jane Doe, backend engineer. Built Go APIs with Gin, PostgreSQL and Redis.",
    "jobDescription": "We need a Go backend engineer with Gin, PostgreSQL, Redis, Docker and API design experience.",
    "language": "en",
    "goals": ["Improve backend positioning"]
  }'
```

Response:

```json
{
  "taskId": "uuid"
}
```

### Query Result

```bash
curl http://localhost:8080/api/v1/analysis/{taskId}
```

### Stream Progress

```bash
curl -N http://localhost:8080/api/v1/analysis/{taskId}/stream
```

SSE events:

- `task_started`
- `jd_parsed`
- `resume_parsed`
- `match_analyzed`
- `keywords_analyzed`
- `sections_optimized`
- `final_resume_generated`
- `task_completed`
- `task_failed`

### Run Sync

```bash
curl -X POST http://localhost:8080/api/v1/analysis/run \
  -H "Content-Type: application/json" \
  -d '{
    "resumeText": "Jane Doe, backend engineer. Built Go APIs with Gin, PostgreSQL and Redis.",
    "jobDescription": "We need a Go backend engineer with Gin, PostgreSQL, Redis, Docker and API design experience.",
    "language": "en",
    "goals": ["Improve backend positioning"]
  }'
```

## Response Shape

```json
{
  "taskId": "uuid",
  "status": "completed",
  "matchReport": {
    "score": 82,
    "summary": "...",
    "strengths": [],
    "weaknesses": []
  },
  "keywordAnalysis": {
    "jobKeywords": [],
    "matchedKeywords": [],
    "missingKeywords": []
  },
  "sectionSuggestions": [
    {
      "section": "Experience",
      "problems": [],
      "suggestions": [],
      "before": "",
      "after": ""
    }
  ],
  "optimizedResumeMarkdown": "..."
}
```

## Frontend Integration Notes

- Use `POST /api/v1/analysis/start` to create a task.
- Open `GET /api/v1/analysis/{taskId}/stream` with `EventSource`.
- Render each SSE event incrementally.
- On `task_completed`, replace local state with the final structured result.
- During early integration, use `POST /api/v1/analysis/run` for a single blocking request.

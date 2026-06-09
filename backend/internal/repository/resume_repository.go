package repository

import (
	"context"
	"encoding/json"
	"errors"

	"resume-agent/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ResumeRepository struct {
	db *pgxpool.Pool
}

func NewResumeRepository(db *pgxpool.Pool) *ResumeRepository {
	return &ResumeRepository{db: db}
}

func (r *ResumeRepository) CreateResume(ctx context.Context, resume *model.ResumeDocument) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO resumes (id, user_id, title, source_type, original_text, created_at, updated_at)
		VALUES ($1::uuid, NULLIF($2, ''), $3, $4, $5, now(), now())
		RETURNING created_at, updated_at
	`, resume.ID, resume.UserID, resume.Title, resume.SourceType, resume.OriginalText).
		Scan(&resume.CreatedAt, &resume.UpdatedAt)
}

func (r *ResumeRepository) GetResume(ctx context.Context, id string) (*model.ResumeDocument, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id::text, COALESCE(user_id, ''), title, source_type, original_text,
		       COALESCE(current_version_id::text, ''), created_at, updated_at
		FROM resumes
		WHERE id = $1::uuid
	`, id)

	resume, err := scanResume(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if resume.CurrentVersionID != "" {
		version, err := r.GetVersion(ctx, resume.CurrentVersionID)
		if err != nil {
			return nil, err
		}
		resume.CurrentVersion = version
	}
	return resume, nil
}

func (r *ResumeRepository) CreateJobDescription(ctx context.Context, jd *model.JobDescription) error {
	parsedJSON, err := json.Marshal(jd.ParsedJSON)
	if err != nil {
		return err
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO job_descriptions (id, title, company, raw_text, parsed_json, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5::jsonb, now(), now())
		RETURNING created_at, updated_at
	`, jd.ID, jd.Title, jd.Company, jd.RawText, string(parsedJSON)).
		Scan(&jd.CreatedAt, &jd.UpdatedAt)
}

func (r *ResumeRepository) CreateVersion(ctx context.Context, version *model.ResumeVersion) error {
	contentJSON, err := json.Marshal(version.ContentJSON)
	if err != nil {
		return err
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO resume_versions (
			id, resume_id, version_name, target_role, target_company, job_description_id,
			analysis_task_id, match_score, content_json, content_markdown, created_at, updated_at
		)
		VALUES (
			$1::uuid, $2::uuid, $3, $4, $5, NULLIF($6, '')::uuid,
			NULLIF($7, '')::uuid, $8, $9::jsonb, $10, now(), now()
		)
		RETURNING created_at, updated_at
	`, version.ID, version.ResumeID, version.VersionName, version.TargetRole, version.TargetCompany,
		version.JobDescriptionID, version.AnalysisTaskID, version.MatchScore, string(contentJSON), version.ContentMarkdown).
		Scan(&version.CreatedAt, &version.UpdatedAt)
}

func (r *ResumeRepository) ListVersions(ctx context.Context, resumeID string) ([]model.ResumeVersion, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, resume_id::text, version_name, target_role, target_company,
		       COALESCE(job_description_id::text, ''), COALESCE(analysis_task_id::text, ''),
		       match_score::float8, content_json, content_markdown, created_at, updated_at
		FROM resume_versions
		WHERE resume_id = $1::uuid
		ORDER BY created_at DESC
	`, resumeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	versions := make([]model.ResumeVersion, 0)
	for rows.Next() {
		version, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		versions = append(versions, *version)
	}
	return versions, rows.Err()
}

func (r *ResumeRepository) GetVersion(ctx context.Context, id string) (*model.ResumeVersion, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id::text, resume_id::text, version_name, target_role, target_company,
		       COALESCE(job_description_id::text, ''), COALESCE(analysis_task_id::text, ''),
		       match_score::float8, content_json, content_markdown, created_at, updated_at
		FROM resume_versions
		WHERE id = $1::uuid
	`, id)
	version, err := scanVersion(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return version, err
}

func (r *ResumeRepository) UpdateVersion(ctx context.Context, version *model.ResumeVersion) error {
	contentJSON, err := json.Marshal(version.ContentJSON)
	if err != nil {
		return err
	}
	row := r.db.QueryRow(ctx, `
		UPDATE resume_versions
		SET version_name = $2,
		    target_role = $3,
		    target_company = $4,
		    match_score = $5,
		    content_json = $6::jsonb,
		    content_markdown = $7,
		    updated_at = now()
		WHERE id = $1::uuid
		RETURNING resume_id::text, COALESCE(job_description_id::text, ''),
		          COALESCE(analysis_task_id::text, ''), created_at, updated_at
	`, version.ID, version.VersionName, version.TargetRole, version.TargetCompany, version.MatchScore,
		string(contentJSON), version.ContentMarkdown)
	err = row.Scan(&version.ResumeID, &version.JobDescriptionID, &version.AnalysisTaskID, &version.CreatedAt, &version.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgx.ErrNoRows
	}
	return err
}

func (r *ResumeRepository) SetCurrentVersion(ctx context.Context, resumeID, versionID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE resumes
		SET current_version_id = $2::uuid, updated_at = now()
		WHERE id = $1::uuid
		  AND EXISTS (
		      SELECT 1 FROM resume_versions
		      WHERE id = $2::uuid AND resume_id = $1::uuid
		  )
	`, resumeID, versionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *ResumeRepository) DuplicateVersion(ctx context.Context, source *model.ResumeVersion, duplicate *model.ResumeVersion) error {
	contentJSON, err := json.Marshal(source.ContentJSON)
	if err != nil {
		return err
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO resume_versions (
			id, resume_id, version_name, target_role, target_company, job_description_id,
			analysis_task_id, match_score, content_json, content_markdown, created_at, updated_at
		)
		VALUES (
			$1::uuid, $2::uuid, $3, $4, $5, NULLIF($6, '')::uuid,
			NULLIF($7, '')::uuid, $8, $9::jsonb, $10, now(), now()
		)
		RETURNING created_at, updated_at
	`, duplicate.ID, source.ResumeID, duplicate.VersionName, source.TargetRole, source.TargetCompany,
		source.JobDescriptionID, source.AnalysisTaskID, source.MatchScore, string(contentJSON), source.ContentMarkdown).
		Scan(&duplicate.CreatedAt, &duplicate.UpdatedAt)
}

func (r *ResumeRepository) AdoptAnalysisResult(
	ctx context.Context,
	resume *model.ResumeDocument,
	jd *model.JobDescription,
	version *model.ResumeVersion,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	parsedJSON, err := json.Marshal(jd.ParsedJSON)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO job_descriptions (id, title, company, raw_text, parsed_json, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5::jsonb, now(), now())
	`, jd.ID, jd.Title, jd.Company, jd.RawText, string(parsedJSON)); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO resumes (id, user_id, title, source_type, original_text, created_at, updated_at)
		VALUES ($1::uuid, NULLIF($2, ''), $3, $4, $5, now(), now())
	`, resume.ID, resume.UserID, resume.Title, resume.SourceType, resume.OriginalText); err != nil {
		return err
	}

	contentJSON, err := json.Marshal(version.ContentJSON)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO resume_versions (
			id, resume_id, version_name, target_role, target_company, job_description_id,
			analysis_task_id, match_score, content_json, content_markdown, created_at, updated_at
		)
		VALUES (
			$1::uuid, $2::uuid, $3, $4, $5, $6::uuid,
			$7::uuid, $8, $9::jsonb, $10, now(), now()
		)
	`, version.ID, version.ResumeID, version.VersionName, version.TargetRole, version.TargetCompany,
		version.JobDescriptionID, version.AnalysisTaskID, version.MatchScore, string(contentJSON), version.ContentMarkdown); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE resumes
		SET current_version_id = $2::uuid, updated_at = now()
		WHERE id = $1::uuid
	`, resume.ID, version.ID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanResume(scanner rowScanner) (*model.ResumeDocument, error) {
	var resume model.ResumeDocument
	err := scanner.Scan(
		&resume.ID,
		&resume.UserID,
		&resume.Title,
		&resume.SourceType,
		&resume.OriginalText,
		&resume.CurrentVersionID,
		&resume.CreatedAt,
		&resume.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &resume, nil
}

func scanVersion(scanner rowScanner) (*model.ResumeVersion, error) {
	var version model.ResumeVersion
	var contentBytes []byte
	err := scanner.Scan(
		&version.ID,
		&version.ResumeID,
		&version.VersionName,
		&version.TargetRole,
		&version.TargetCompany,
		&version.JobDescriptionID,
		&version.AnalysisTaskID,
		&version.MatchScore,
		&contentBytes,
		&version.ContentMarkdown,
		&version.CreatedAt,
		&version.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(contentBytes, &version.ContentJSON); err != nil {
		return nil, err
	}
	return &version, nil
}

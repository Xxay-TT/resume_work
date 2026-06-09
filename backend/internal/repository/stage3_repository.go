package repository

import (
	"context"
	"encoding/json"
	"errors"

	"resume-agent/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Stage3Repository struct {
	db *pgxpool.Pool
}

func NewStage3Repository(db *pgxpool.Pool) *Stage3Repository {
	return &Stage3Repository{db: db}
}

func (r *Stage3Repository) CreateATSCheck(ctx context.Context, check *model.ATSCheck) error {
	resultJSON, err := json.Marshal(check.Result)
	if err != nil {
		return err
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO ats_checks (id, resume_version_id, job_description_id, score, result_json, created_at)
		VALUES ($1::uuid, $2::uuid, NULLIF($3, '')::uuid, $4, $5::jsonb, now())
		RETURNING created_at
	`, check.ID, check.ResumeVersionID, check.JobDescriptionID, check.Score, string(resultJSON)).
		Scan(&check.CreatedAt)
}

func (r *Stage3Repository) GetATSCheck(ctx context.Context, id string) (*model.ATSCheck, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id::text, resume_version_id::text, COALESCE(job_description_id::text, ''),
		       score::float8, result_json, created_at
		FROM ats_checks
		WHERE id = $1::uuid
	`, id)
	check, err := scanATSCheck(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return check, err
}

func (r *Stage3Repository) ListTemplates(ctx context.Context) ([]model.ResumeTemplate, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, language, ats_friendly, supported_formats,
		       template_config_json, preview_image_url, created_at, updated_at
		FROM resume_templates
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	templates := make([]model.ResumeTemplate, 0)
	for rows.Next() {
		template, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, *template)
	}
	return templates, rows.Err()
}

func (r *Stage3Repository) GetTemplate(ctx context.Context, id string) (*model.ResumeTemplate, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, name, description, language, ats_friendly, supported_formats,
		       template_config_json, preview_image_url, created_at, updated_at
		FROM resume_templates
		WHERE id = $1
	`, id)
	template, err := scanTemplate(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return template, err
}

func (r *Stage3Repository) GetJobDescription(ctx context.Context, id string) (*model.JobDescription, error) {
	if id == "" {
		return nil, nil
	}
	row := r.db.QueryRow(ctx, `
		SELECT id::text, title, company, raw_text, parsed_json, created_at, updated_at
		FROM job_descriptions
		WHERE id = $1::uuid
	`, id)
	jd, err := scanJobDescription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return jd, err
}

func (r *Stage3Repository) CreateExportFile(ctx context.Context, file *model.ExportFile) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO export_files (
			id, resume_version_id, template_id, format, file_name, file_path,
			status, error_message, created_at, updated_at
		)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, now(), now())
		RETURNING created_at, updated_at
	`, file.ID, file.ResumeVersionID, file.TemplateID, file.Format, file.FileName, file.FilePath,
		file.Status, file.ErrorMessage).Scan(&file.CreatedAt, &file.UpdatedAt)
}

func (r *Stage3Repository) UpdateExportFile(ctx context.Context, file *model.ExportFile) error {
	return r.db.QueryRow(ctx, `
		UPDATE export_files
		SET file_name = $2,
		    file_path = $3,
		    status = $4,
		    error_message = $5,
		    updated_at = now()
		WHERE id = $1::uuid
		RETURNING created_at, updated_at
	`, file.ID, file.FileName, file.FilePath, file.Status, file.ErrorMessage).
		Scan(&file.CreatedAt, &file.UpdatedAt)
}

func (r *Stage3Repository) GetExportFile(ctx context.Context, id string) (*model.ExportFile, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id::text, resume_version_id::text, template_id, format, file_name, file_path,
		       status, error_message, created_at, updated_at
		FROM export_files
		WHERE id = $1::uuid
	`, id)
	file, err := scanExportFile(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return file, err
}

func (r *Stage3Repository) ListExportFiles(ctx context.Context, versionID string) ([]model.ExportFile, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, resume_version_id::text, template_id, format, file_name, file_path,
		       status, error_message, created_at, updated_at
		FROM export_files
		WHERE resume_version_id = $1::uuid
		ORDER BY created_at DESC
	`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]model.ExportFile, 0)
	for rows.Next() {
		file, err := scanExportFile(rows)
		if err != nil {
			return nil, err
		}
		files = append(files, *file)
	}
	return files, rows.Err()
}

func scanATSCheck(scanner rowScanner) (*model.ATSCheck, error) {
	var check model.ATSCheck
	var resultBytes []byte
	err := scanner.Scan(&check.ID, &check.ResumeVersionID, &check.JobDescriptionID, &check.Score, &resultBytes, &check.CreatedAt)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(resultBytes, &check.Result); err != nil {
		return nil, err
	}
	return &check, nil
}

func scanTemplate(scanner rowScanner) (*model.ResumeTemplate, error) {
	var template model.ResumeTemplate
	var configBytes []byte
	err := scanner.Scan(
		&template.ID,
		&template.Name,
		&template.Description,
		&template.Language,
		&template.ATSFriendly,
		&template.SupportedFormats,
		&configBytes,
		&template.PreviewImageURL,
		&template.CreatedAt,
		&template.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(configBytes, &template.TemplateConfigJSON); err != nil {
		return nil, err
	}
	return &template, nil
}

func scanJobDescription(scanner rowScanner) (*model.JobDescription, error) {
	var jd model.JobDescription
	var parsedBytes []byte
	err := scanner.Scan(&jd.ID, &jd.Title, &jd.Company, &jd.RawText, &parsedBytes, &jd.CreatedAt, &jd.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(parsedBytes) > 0 {
		_ = json.Unmarshal(parsedBytes, &jd.ParsedJSON)
	}
	return &jd, nil
}

func scanExportFile(scanner rowScanner) (*model.ExportFile, error) {
	var file model.ExportFile
	err := scanner.Scan(
		&file.ID,
		&file.ResumeVersionID,
		&file.TemplateID,
		&file.Format,
		&file.FileName,
		&file.FilePath,
		&file.Status,
		&file.ErrorMessage,
		&file.CreatedAt,
		&file.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

package repository

import (
	"context"
	"encoding/json"
	"errors"

	"resume-agent/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalysisRepository struct {
	db *pgxpool.Pool
}

func NewAnalysisRepository(db *pgxpool.Pool) *AnalysisRepository {
	return &AnalysisRepository{db: db}
}

func (r *AnalysisRepository) Create(ctx context.Context, task *model.AnalysisTask) error {
	if task.RunType == "" {
		task.RunType = model.RunTypeAnalysis
	}
	goals := nonNilStringSlice(task.Goals)
	targetJDIDs := nonNilStringSlice(task.TargetJDIDs)
	generatedVersionIDs := nonNilStringSlice(task.GeneratedVersionIDs)
	_, err := r.db.Exec(ctx, `
		INSERT INTO analysis_tasks (
			id, run_type, status, resume_id, base_version_id, target_jd_ids,
			generated_version_ids, questions_json, answers_json,
			resume_text, job_description, language, goals, created_at, updated_at
		)
		VALUES (
			$1::uuid, $2, $3, NULLIF($4, '')::uuid, NULLIF($5, '')::uuid, $6,
			$7, $8::jsonb, $9::jsonb,
			$10, $11, $12, $13, now(), now()
		)
	`, task.ID, task.RunType, task.Status, task.ResumeID, task.BaseVersionID, targetJDIDs,
		generatedVersionIDs, mustJSON(task.Questions), mustJSON(task.Answers),
		task.ResumeText, task.JobDescription, task.Language, goals)
	return err
}

func (r *AnalysisRepository) GetByID(ctx context.Context, id string) (*model.AnalysisTask, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id::text, run_type, status, COALESCE(resume_id::text, ''),
		       COALESCE(base_version_id::text, ''), target_jd_ids, generated_version_ids,
		       questions_json, answers_json, resume_text, job_description, language, goals,
		       result_json, COALESCE(error_message, ''), created_at, updated_at
		FROM analysis_tasks
		WHERE id = $1::uuid
	`, id)

	task, err := scanAnalysisTask(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return task, err
}

func (r *AnalysisRepository) List(ctx context.Context, filter model.AgentRunFilter) ([]model.AgentRun, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, run_type, status, COALESCE(resume_id::text, ''),
		       COALESCE(base_version_id::text, ''), target_jd_ids, generated_version_ids,
		       questions_json, answers_json, COALESCE(error_message, ''), created_at, updated_at
		FROM analysis_tasks
		WHERE ($1 = '' OR status = $1)
		  AND ($2 = '' OR run_type = $2)
		  AND ($3 = '' OR resume_id = $3::uuid)
		ORDER BY created_at DESC
		LIMIT 100
	`, filter.Status, filter.RunType, filter.ResumeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	runs := make([]model.AgentRun, 0)
	for rows.Next() {
		var run model.AgentRun
		var questionsBytes []byte
		var answersBytes []byte
		err := rows.Scan(
			&run.TaskID,
			&run.RunType,
			&run.Status,
			&run.ResumeID,
			&run.BaseVersionID,
			&run.TargetJDIDs,
			&run.GeneratedVersionIDs,
			&questionsBytes,
			&answersBytes,
			&run.ErrorMessage,
			&run.CreatedAt,
			&run.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		run.RunID = run.TaskID
		if err := json.Unmarshal(questionsBytes, &run.Questions); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(answersBytes, &run.Answers); err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (r *AnalysisRepository) UpdateStatus(ctx context.Context, id string, status model.AnalysisStatus, errorMessage string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE analysis_tasks
		SET status = $2, error_message = NULLIF($3, ''), updated_at = now()
		WHERE id = $1::uuid
	`, id, status, errorMessage)
	return err
}

func (r *AnalysisRepository) Complete(ctx context.Context, id string, result *model.AnalysisResult) error {
	resultJSON, err := result.ToJSON()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `
		UPDATE analysis_tasks
		SET status = $2, result_json = $3::jsonb, error_message = NULL, updated_at = now()
		WHERE id = $1::uuid
	`, id, model.StatusCompleted, string(resultJSON))
	return err
}

func (r *AnalysisRepository) Fail(ctx context.Context, id string, errorMessage string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE analysis_tasks
		SET status = $2, error_message = $3, updated_at = now()
		WHERE id = $1::uuid
	`, id, model.StatusFailed, errorMessage)
	return err
}

func (r *AnalysisRepository) AddGeneratedVersionID(ctx context.Context, taskID, versionID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE analysis_tasks
		SET generated_version_ids = array_append(
		        array_remove(generated_version_ids, $2),
		        $2
		    ),
		    updated_at = now()
		WHERE id = $1::uuid
	`, taskID, versionID)
	return err
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanAnalysisTask(scanner taskScanner) (*model.AnalysisTask, error) {
	var task model.AnalysisTask
	var resultBytes []byte
	var questionsBytes []byte
	var answersBytes []byte

	err := scanner.Scan(
		&task.ID,
		&task.RunType,
		&task.Status,
		&task.ResumeID,
		&task.BaseVersionID,
		&task.TargetJDIDs,
		&task.GeneratedVersionIDs,
		&questionsBytes,
		&answersBytes,
		&task.ResumeText,
		&task.JobDescription,
		&task.Language,
		&task.Goals,
		&resultBytes,
		&task.ErrorMessage,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(questionsBytes, &task.Questions); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(answersBytes, &task.Answers); err != nil {
		return nil, err
	}

	if len(resultBytes) > 0 {
		var result model.AnalysisResult
		if err := json.Unmarshal(resultBytes, &result); err != nil {
			return nil, err
		}
		result.AttachRun(task)
		task.Result = &result
	}

	return &task, nil
}

func mustJSON(value any) string {
	if value == nil {
		return "[]"
	}
	body, err := json.Marshal(value)
	if err != nil {
		return "[]"
	}
	return string(body)
}

func nonNilStringSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

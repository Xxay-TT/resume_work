package ats

import (
	"context"

	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	stage3Repo *repository.Stage3Repository
	resumeRepo *repository.ResumeRepository
}

type CheckRequest struct {
	ResumeVersionID  string `json:"resumeVersionId" binding:"required"`
	JobDescriptionID string `json:"jobDescriptionId"`
	TemplateID       string `json:"templateId"`
}

func NewService(stage3Repo *repository.Stage3Repository, resumeRepo *repository.ResumeRepository) *Service {
	return &Service{stage3Repo: stage3Repo, resumeRepo: resumeRepo}
}

func (s *Service) Check(ctx context.Context, req CheckRequest) (*model.ATSCheckResult, error) {
	version, err := s.resumeRepo.GetVersion(ctx, req.ResumeVersionID)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, pgx.ErrNoRows
	}

	jdID := req.JobDescriptionID
	if jdID == "" {
		jdID = version.JobDescriptionID
	}
	jd, err := s.stage3Repo.GetJobDescription(ctx, jdID)
	if err != nil {
		return nil, err
	}

	var tmpl *model.ResumeTemplate
	if req.TemplateID != "" {
		tmpl, err = s.stage3Repo.GetTemplate(ctx, req.TemplateID)
		if err != nil {
			return nil, err
		}
		if tmpl == nil {
			return nil, pgx.ErrNoRows
		}
	}

	result := Check(version, jd, tmpl)
	checkID := uuid.NewString()
	result.ID = checkID
	check := &model.ATSCheck{
		ID:               checkID,
		ResumeVersionID:  version.ID,
		JobDescriptionID: jdID,
		Score:            result.Score,
		Result:           result,
	}
	if err := s.stage3Repo.CreateATSCheck(ctx, check); err != nil {
		return nil, err
	}
	return &check.Result, nil
}

func (s *Service) Get(ctx context.Context, id string) (*model.ATSCheckResult, error) {
	check, err := s.stage3Repo.GetATSCheck(ctx, id)
	if err != nil {
		return nil, err
	}
	if check == nil {
		return nil, nil
	}
	check.Result.ID = check.ID
	return &check.Result, nil
}

package template

import (
	"context"

	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	stage3Repo *repository.Stage3Repository
	resumeRepo *repository.ResumeRepository
}

type ApplyTemplateRequest struct {
	TemplateID string `json:"templateId" binding:"required"`
}

func NewService(stage3Repo *repository.Stage3Repository, resumeRepo *repository.ResumeRepository) *Service {
	return &Service{stage3Repo: stage3Repo, resumeRepo: resumeRepo}
}

func (s *Service) List(ctx context.Context) ([]model.ResumeTemplate, error) {
	return s.stage3Repo.ListTemplates(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (*model.ResumeTemplate, error) {
	return s.stage3Repo.GetTemplate(ctx, id)
}

func (s *Service) Preview(ctx context.Context, versionID, templateID string) (*model.ResumePreview, error) {
	version, tmpl, err := s.loadVersionAndTemplate(ctx, versionID, templateID)
	if err != nil {
		return nil, err
	}
	return &model.ResumePreview{
		VersionID:  version.ID,
		TemplateID: tmpl.ID,
		HTML:       RenderHTML(version, tmpl),
	}, nil
}

func (s *Service) Apply(ctx context.Context, versionID string, req ApplyTemplateRequest) (*model.ResumePreview, error) {
	return s.Preview(ctx, versionID, req.TemplateID)
}

func (s *Service) loadVersionAndTemplate(ctx context.Context, versionID, templateID string) (*model.ResumeVersion, *model.ResumeTemplate, error) {
	version, err := s.resumeRepo.GetVersion(ctx, versionID)
	if err != nil {
		return nil, nil, err
	}
	if version == nil {
		return nil, nil, pgx.ErrNoRows
	}
	if templateID == "" {
		templateID = "ats-simple"
	}
	tmpl, err := s.stage3Repo.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, nil, err
	}
	if tmpl == nil {
		return nil, nil, pgx.ErrNoRows
	}
	return version, tmpl, nil
}

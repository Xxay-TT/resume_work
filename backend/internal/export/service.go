package export

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	stage3Repo *repository.Stage3Repository
	resumeRepo *repository.ResumeRepository
	storage    Storage
}

type CreateRequest struct {
	ResumeVersionID string `json:"resumeVersionId" binding:"required"`
	TemplateID      string `json:"templateId" binding:"required"`
	Format          string `json:"format" binding:"required,oneof=pdf docx"`
}

type CreateResponse struct {
	ExportID    string             `json:"exportId"`
	Status      model.ExportStatus `json:"status"`
	DownloadURL string             `json:"downloadUrl"`
}

func NewService(stage3Repo *repository.Stage3Repository, resumeRepo *repository.ResumeRepository, storage Storage) *Service {
	return &Service{stage3Repo: stage3Repo, resumeRepo: resumeRepo, storage: storage}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (*CreateResponse, error) {
	version, err := s.resumeRepo.GetVersion(ctx, req.ResumeVersionID)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, pgx.ErrNoRows
	}
	tmpl, err := s.stage3Repo.GetTemplate(ctx, req.TemplateID)
	if err != nil {
		return nil, err
	}
	if tmpl == nil {
		return nil, pgx.ErrNoRows
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	file := &model.ExportFile{
		ID:              uuid.NewString(),
		ResumeVersionID: version.ID,
		TemplateID:      tmpl.ID,
		Format:          format,
		FileName:        exportFileName(version.ID, tmpl.ID, format),
		Status:          model.ExportStatusPending,
	}
	if err := s.stage3Repo.CreateExportFile(ctx, file); err != nil {
		return nil, err
	}

	data, genErr := s.generate(version, tmpl, format)
	if genErr == nil {
		file.FilePath, genErr = s.storage.Save(file.FileName, data)
	}
	if genErr != nil {
		file.Status = model.ExportStatusFailed
		file.ErrorMessage = genErr.Error()
		_ = s.stage3Repo.UpdateExportFile(ctx, file)
		return nil, genErr
	}

	file.Status = model.ExportStatusCompleted
	if err := s.stage3Repo.UpdateExportFile(ctx, file); err != nil {
		return nil, err
	}
	return &CreateResponse{
		ExportID:    file.ID,
		Status:      file.Status,
		DownloadURL: "/api/v1/exports/" + file.ID + "/download",
	}, nil
}

func (s *Service) Get(ctx context.Context, id string) (*model.ExportFile, error) {
	return s.stage3Repo.GetExportFile(ctx, id)
}

func (s *Service) ListByVersion(ctx context.Context, versionID string) ([]model.ExportFile, error) {
	return s.stage3Repo.ListExportFiles(ctx, versionID)
}

func (s *Service) Read(ctx context.Context, id string) (*model.ExportFile, []byte, error) {
	file, err := s.stage3Repo.GetExportFile(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if file == nil {
		return nil, nil, pgx.ErrNoRows
	}
	if file.Status != model.ExportStatusCompleted {
		return file, nil, fmt.Errorf("export file is not completed")
	}
	data, err := s.storage.Read(file.FilePath)
	return file, data, err
}

func (s *Service) generate(version *model.ResumeVersion, tmpl *model.ResumeTemplate, format string) ([]byte, error) {
	switch format {
	case "pdf":
		return GeneratePDF(version, tmpl)
	case "docx":
		return GenerateDOCX(version, tmpl)
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

func exportFileName(versionID, templateID, format string) string {
	safeTemplate := strings.ReplaceAll(templateID, "/", "-")
	ts := time.Now().Format("20060102-150405")
	return filepath.Base(fmt.Sprintf("%s_%s_%s.%s", versionID, safeTemplate, ts, format))
}

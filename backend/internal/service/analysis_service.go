package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"

	"resume-agent/backend/internal/agent"
	exportservice "resume-agent/backend/internal/export"
	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/repository"
	"resume-agent/backend/internal/stream"

	"github.com/google/uuid"
)

var (
	ErrAnalysisTaskNotFound   = errors.New("analysis task not found")
	ErrAnalysisReportUnusable = errors.New("analysis report is unavailable")
)

type AnalysisService struct {
	repo         *repository.AnalysisRepository
	orchestrator *agent.Orchestrator
	broker       *stream.Broker
}

func NewAnalysisService(repo *repository.AnalysisRepository, orchestrator *agent.Orchestrator, broker *stream.Broker) *AnalysisService {
	return &AnalysisService{repo: repo, orchestrator: orchestrator, broker: broker}
}

func (s *AnalysisService) StartAsync(ctx context.Context, input model.ResumeInput) (string, error) {
	task := &model.AnalysisTask{
		ID:             uuid.NewString(),
		Status:         model.StatusPending,
		RunType:        model.RunTypeAnalysis,
		ResumeID:       input.ResumeID,
		BaseVersionID:  input.BaseVersionID,
		TargetJDIDs:    input.TargetJDIDs,
		ResumeText:     input.ResumeText,
		JobDescription: input.JobDescription,
		Language:       input.Language,
		Goals:          input.Goals,
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return "", err
	}

	go s.runTask(context.Background(), task)
	return task.ID, nil
}

func (s *AnalysisService) RunSync(ctx context.Context, input model.ResumeInput) (*model.AnalysisResult, error) {
	task := &model.AnalysisTask{
		ID:             uuid.NewString(),
		Status:         model.StatusPending,
		RunType:        model.RunTypeAnalysis,
		ResumeID:       input.ResumeID,
		BaseVersionID:  input.BaseVersionID,
		TargetJDIDs:    input.TargetJDIDs,
		ResumeText:     input.ResumeText,
		JobDescription: input.JobDescription,
		Language:       input.Language,
		Goals:          input.Goals,
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	return s.runTask(ctx, task)
}

func (s *AnalysisService) Get(ctx context.Context, taskID string) (*model.AnalysisTask, error) {
	return s.repo.GetByID(ctx, taskID)
}

func (s *AnalysisService) List(ctx context.Context, filter model.AgentRunFilter) ([]model.AgentRun, error) {
	return s.repo.List(ctx, filter)
}

func (s *AnalysisService) ExportReportPDF(ctx context.Context, taskID string) ([]byte, string, error) {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		return nil, "", err
	}
	if task == nil {
		return nil, "", ErrAnalysisTaskNotFound
	}
	if task.Status != model.StatusCompleted || task.Result == nil {
		return nil, "", ErrAnalysisReportUnusable
	}
	task.Result.AttachRun(*task)
	data, err := exportservice.GenerateAnalysisReportPDF(task)
	if err != nil {
		return nil, "", err
	}
	return data, fmt.Sprintf("analysis-report-%s.pdf", task.ID), nil
}

func (s *AnalysisService) runTask(ctx context.Context, task *model.AnalysisTask) (result *model.AnalysisResult, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("analysis task panic: %v", recovered)
			log.Printf("analysis task panic task=%s err=%v stack=%s", task.ID, recovered, string(debug.Stack()))
			_ = s.repo.Fail(context.Background(), task.ID, err.Error())
			s.broker.Publish(context.Background(), task.ID, string(agent.EventTaskFailed), map[string]string{"error": err.Error()})
		}
	}()

	if err := s.repo.UpdateStatus(ctx, task.ID, model.StatusRunning, ""); err != nil {
		return nil, err
	}
	task.Status = model.StatusRunning

	result, err = s.orchestrator.Run(ctx, task)
	if err != nil {
		log.Printf("analysis task failed task=%s err=%v", task.ID, err)
		_ = s.repo.Fail(context.Background(), task.ID, err.Error())
		s.broker.Publish(context.Background(), task.ID, string(agent.EventTaskFailed), map[string]string{"error": err.Error()})
		return nil, err
	}
	task.Status = model.StatusCompleted
	result.AttachRun(*task)
	if err := s.repo.Complete(ctx, task.ID, result); err != nil {
		log.Printf("analysis task complete update failed task=%s err=%v", task.ID, err)
		return nil, err
	}
	return result, nil
}

package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"resume-agent/backend/internal/llm"
	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/repository"

	"github.com/google/uuid"
)

type EventName string

const (
	EventTaskStarted          EventName = "task_started"
	EventJDParsed             EventName = "jd_parsed"
	EventResumeParsed         EventName = "resume_parsed"
	EventMatchAnalyzed        EventName = "match_analyzed"
	EventKeywordsAnalyzed     EventName = "keywords_analyzed"
	EventSectionsOptimized    EventName = "sections_optimized"
	EventFinalResumeGenerated EventName = "final_resume_generated"
	EventTaskCompleted        EventName = "task_completed"
	EventTaskFailed           EventName = "task_failed"
)

type ProgressEvent struct {
	Event  string `json:"event"`
	TaskID string `json:"taskId"`
	Data   any    `json:"data,omitempty"`
}

type EmitFunc func(ctx context.Context, event ProgressEvent)

type Orchestrator struct {
	provider   llm.Provider
	llmLogRepo *repository.LLMLogRepository
	emit       EmitFunc
}

func NewOrchestrator(provider llm.Provider, llmLogRepo *repository.LLMLogRepository, emit EmitFunc) *Orchestrator {
	return &Orchestrator{provider: provider, llmLogRepo: llmLogRepo, emit: emit}
}

func (o *Orchestrator) Run(ctx context.Context, task *model.AnalysisTask) (*model.AnalysisResult, error) {
	o.emitProgress(ctx, EventTaskStarted, task.ID, map[string]string{"status": string(model.StatusRunning)})

	system, user := jdParsePrompt(task.JobDescription, task.Language)
	var parsedJD map[string]any
	if err := o.generateJSON(ctx, task.ID, PromptJDParse, system, user, &parsedJD); err != nil {
		return nil, err
	}
	o.emitProgress(ctx, EventJDParsed, task.ID, parsedJD)

	system, user = resumeParsePrompt(task.ResumeText, task.Language)
	var parsedResume map[string]any
	if err := o.generateJSON(ctx, task.ID, PromptResumeParse, system, user, &parsedResume); err != nil {
		return nil, err
	}
	o.emitProgress(ctx, EventResumeParsed, task.ID, parsedResume)

	system, user = matchAnalysisPrompt(parsedJD, parsedResume, task.Goals, task.Language)
	var matchReport model.MatchReport
	if err := o.generateJSON(ctx, task.ID, PromptMatchAnalysis, system, user, &matchReport); err != nil {
		return nil, err
	}
	o.emitProgress(ctx, EventMatchAnalyzed, task.ID, matchReport)

	system, user = keywordAnalysisPrompt(parsedJD, parsedResume, task.Language)
	var keywordAnalysis model.KeywordAnalysis
	if err := o.generateJSON(ctx, task.ID, PromptKeywordAnalysis, system, user, &keywordAnalysis); err != nil {
		return nil, err
	}
	o.emitProgress(ctx, EventKeywordsAnalyzed, task.ID, keywordAnalysis)

	system, user = sectionOptimizePrompt(parsedJD, parsedResume, matchReport, keywordAnalysis, task.Language)
	var sectionPayload struct {
		SectionSuggestions []model.SectionSuggestion `json:"sectionSuggestions"`
	}
	if err := o.generateJSON(ctx, task.ID, PromptSectionOptimize, system, user, &sectionPayload); err != nil {
		return nil, err
	}
	o.emitProgress(ctx, EventSectionsOptimized, task.ID, sectionPayload.SectionSuggestions)

	system, user = finalResumePrompt(task.ResumeText, parsedJD, parsedResume, sectionPayload.SectionSuggestions, task.Language)
	var finalPayload struct {
		OptimizedResumeMarkdown string `json:"optimizedResumeMarkdown"`
	}
	if err := o.generateJSON(ctx, task.ID, PromptFinalResume, system, user, &finalPayload); err != nil {
		return nil, err
	}
	o.emitProgress(ctx, EventFinalResumeGenerated, task.ID, map[string]string{"optimizedResumeMarkdown": finalPayload.OptimizedResumeMarkdown})

	result := &model.AnalysisResult{
		TaskID:                  task.ID,
		Status:                  model.StatusCompleted,
		MatchReport:             matchReport,
		KeywordAnalysis:         keywordAnalysis,
		SectionSuggestions:      sectionPayload.SectionSuggestions,
		OptimizedResumeMarkdown: finalPayload.OptimizedResumeMarkdown,
		ParsedJD:                parsedJD,
		ParsedResume:            parsedResume,
	}
	o.emitProgress(ctx, EventTaskCompleted, task.ID, result)
	return result, nil
}

func (o *Orchestrator) generateJSON(ctx context.Context, taskID string, promptType PromptType, systemPrompt, userPrompt string, target any) error {
	resp, err := o.provider.Generate(ctx, llm.GenerateRequest{
		TaskID:             taskID,
		PromptType:         string(promptType),
		SystemPrompt:       systemPrompt,
		UserPrompt:         userPrompt,
		Temperature:        0.2,
		ResponseFormatJSON: true,
	})
	if err != nil {
		o.logLLMError(ctx, taskID, promptType, err)
		return fmt.Errorf("%s failed: %w", promptType, err)
	}

	if err := o.llmLogRepo.Create(ctx, &model.LLMLog{
		ID:             uuid.NewString(),
		TaskID:         taskID,
		Provider:       resp.Provider,
		Model:          resp.Model,
		PromptType:     string(promptType),
		RequestJSON:    resp.RequestJSON,
		ResponseJSON:   resp.ResponseJSON,
		LatencyMS:      resp.LatencyMillis,
		TokenUsageJSON: resp.TokenUsage,
	}); err != nil {
		log.Printf("create llm log failed task=%s prompt=%s: %v", taskID, promptType, err)
	}

	if err := decodeLLMJSON(resp.Content, target); err != nil {
		return fmt.Errorf("%s JSON parse failed: %w", promptType, err)
	}
	return nil
}

func (o *Orchestrator) emitProgress(ctx context.Context, event EventName, taskID string, data any) {
	if o.emit == nil {
		return
	}
	o.emit(ctx, ProgressEvent{Event: string(event), TaskID: taskID, Data: data})
}

func (o *Orchestrator) logLLMError(ctx context.Context, taskID string, promptType PromptType, err error) {
	body, _ := json.Marshal(map[string]string{"error": err.Error()})
	if logErr := o.llmLogRepo.Create(ctx, &model.LLMLog{
		ID:           uuid.NewString(),
		TaskID:       taskID,
		Provider:     "openai-compatible",
		Model:        "",
		PromptType:   string(promptType),
		ResponseJSON: body,
	}); logErr != nil {
		log.Printf("create llm error log failed task=%s prompt=%s: %v", taskID, promptType, logErr)
	}
}

func decodeLLMJSON(content string, target any) error {
	candidates := []string{
		strings.TrimSpace(content),
		stripCodeFence(content),
		extractJSONObject(content),
	}
	var lastErr error
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if err := json.Unmarshal([]byte(candidate), target); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("empty LLM response")
	}
	return lastErr
}

func stripCodeFence(content string) string {
	trimmed := strings.TrimSpace(content)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}

func extractJSONObject(content string) string {
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return ""
	}
	return content[start : end+1]
}

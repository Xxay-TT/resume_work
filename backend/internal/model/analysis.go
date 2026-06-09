package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type AnalysisStatus string
type AgentRunType string

const (
	StatusPending   AnalysisStatus = "pending"
	StatusRunning   AnalysisStatus = "running"
	StatusCompleted AnalysisStatus = "completed"
	StatusFailed    AnalysisStatus = "failed"

	RunTypeAnalysis AgentRunType = "analysis"
)

type AnalysisTask struct {
	ID                  string
	RunType             AgentRunType
	Status              AnalysisStatus
	ResumeID            string
	BaseVersionID       string
	TargetJDIDs         []string
	GeneratedVersionIDs []string
	Questions           []AgentQuestion
	Answers             []QuestionAnswer
	ResumeText          string
	JobDescription      string
	Language            string
	Goals               []string
	Result              *AnalysisResult
	ErrorMessage        string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type AnalysisResult struct {
	TaskID                  string              `json:"taskId"`
	RunID                   string              `json:"runId,omitempty"`
	RunType                 AgentRunType        `json:"runType,omitempty"`
	Status                  AnalysisStatus      `json:"status"`
	ResumeID                string              `json:"resumeId,omitempty"`
	BaseVersionID           string              `json:"baseVersionId,omitempty"`
	TargetJDIDs             []string            `json:"targetJdIds,omitempty"`
	GeneratedVersionIDs     []string            `json:"generatedVersionIds,omitempty"`
	Questions               []AgentQuestion     `json:"questions,omitempty"`
	Answers                 []QuestionAnswer    `json:"answers,omitempty"`
	ErrorMessage            string              `json:"error,omitempty"`
	MatchReport             MatchReport         `json:"matchReport"`
	KeywordAnalysis         KeywordAnalysis     `json:"keywordAnalysis"`
	SectionSuggestions      []SectionSuggestion `json:"sectionSuggestions"`
	OptimizedResumeMarkdown string              `json:"optimizedResumeMarkdown"`
	ParsedJD                map[string]any      `json:"parsedJd,omitempty"`
	ParsedResume            map[string]any      `json:"parsedResume,omitempty"`
	Metadata                map[string]any      `json:"metadata,omitempty"`
	CreatedAt               time.Time           `json:"createdAt,omitempty"`
	UpdatedAt               time.Time           `json:"updatedAt,omitempty"`
}

type MatchReport struct {
	Score      float64  `json:"score"`
	Summary    string   `json:"summary"`
	Strengths  []string `json:"strengths"`
	Weaknesses []string `json:"weaknesses"`
}

type KeywordAnalysis struct {
	JobKeywords     []string `json:"jobKeywords"`
	MatchedKeywords []string `json:"matchedKeywords"`
	MissingKeywords []string `json:"missingKeywords"`
}

type SectionSuggestion struct {
	Section     string   `json:"section"`
	Problems    []string `json:"problems"`
	Suggestions []string `json:"suggestions"`
	Before      string   `json:"before"`
	After       string   `json:"after"`
}

type AgentQuestionStatus string

const (
	QuestionPending  AgentQuestionStatus = "pending"
	QuestionAnswered AgentQuestionStatus = "answered"
	QuestionSkipped  AgentQuestionStatus = "skipped"
)

type AgentQuestion struct {
	ID      string              `json:"id"`
	Text    string              `json:"text"`
	Reason  string              `json:"reason"`
	Status  AgentQuestionStatus `json:"status"`
	Section string              `json:"section,omitempty"`
}

type QuestionAnswer struct {
	QuestionID string    `json:"questionId"`
	Answer     string    `json:"answer"`
	Skipped    bool      `json:"skipped"`
	CreatedAt  time.Time `json:"createdAt,omitempty"`
}

type AgentRun struct {
	RunID               string           `json:"runId"`
	TaskID              string           `json:"taskId"`
	RunType             AgentRunType     `json:"runType"`
	Status              AnalysisStatus   `json:"status"`
	ResumeID            string           `json:"resumeId,omitempty"`
	BaseVersionID       string           `json:"baseVersionId,omitempty"`
	TargetJDIDs         []string         `json:"targetJdIds"`
	GeneratedVersionIDs []string         `json:"generatedVersionIds"`
	Questions           []AgentQuestion  `json:"questions"`
	Answers             []QuestionAnswer `json:"answers"`
	ErrorMessage        string           `json:"error,omitempty"`
	CreatedAt           time.Time        `json:"createdAt"`
	UpdatedAt           time.Time        `json:"updatedAt"`
}

type AgentRunFilter struct {
	Status   string
	RunType  string
	ResumeID string
}

func (s *SectionSuggestion) UnmarshalJSON(data []byte) error {
	type sectionSuggestionAlias SectionSuggestion
	var raw struct {
		sectionSuggestionAlias
		Before any `json:"before"`
		After  any `json:"after"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*s = SectionSuggestion(raw.sectionSuggestionAlias)
	s.Before = normalizeTextField(raw.Before)
	s.After = normalizeTextField(raw.After)
	return nil
}

func normalizeTextField(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			text := normalizeTextField(item)
			if text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		if b, err := json.Marshal(v); err == nil {
			return string(b)
		}
		return fmt.Sprint(v)
	default:
		return fmt.Sprint(v)
	}
}

func (r *AnalysisResult) ToJSON() ([]byte, error) {
	if r == nil {
		return nil, nil
	}
	return json.Marshal(r)
}

func (r *AnalysisResult) AttachRun(task AnalysisTask) {
	if r == nil {
		return
	}
	r.TaskID = task.ID
	r.RunID = task.ID
	r.RunType = task.RunType
	r.Status = task.Status
	r.ResumeID = task.ResumeID
	r.BaseVersionID = task.BaseVersionID
	r.TargetJDIDs = task.TargetJDIDs
	r.GeneratedVersionIDs = task.GeneratedVersionIDs
	r.Questions = task.Questions
	r.Answers = task.Answers
	r.ErrorMessage = task.ErrorMessage
	r.CreatedAt = task.CreatedAt
	r.UpdatedAt = task.UpdatedAt
}

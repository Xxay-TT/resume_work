package model

import "time"

type ExportStatus string

const (
	ExportStatusPending   ExportStatus = "pending"
	ExportStatusCompleted ExportStatus = "completed"
	ExportStatusFailed    ExportStatus = "failed"
)

type ExportFile struct {
	ID              string       `json:"id"`
	ResumeVersionID string       `json:"resumeVersionId"`
	TemplateID      string       `json:"templateId"`
	Format          string       `json:"format"`
	FileName        string       `json:"fileName"`
	FilePath        string       `json:"filePath,omitempty"`
	Status          ExportStatus `json:"status"`
	ErrorMessage    string       `json:"errorMessage,omitempty"`
	CreatedAt       time.Time    `json:"createdAt"`
	UpdatedAt       time.Time    `json:"updatedAt"`
}

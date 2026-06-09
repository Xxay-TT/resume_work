package model

import "time"

type ResumeTemplate struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	Description        string         `json:"description"`
	Language           string         `json:"language"`
	ATSFriendly        bool           `json:"atsFriendly"`
	SupportedFormats   []string       `json:"supportedFormats"`
	TemplateConfigJSON map[string]any `json:"templateConfigJson"`
	PreviewImageURL    string         `json:"previewImageUrl,omitempty"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
}

type ResumePreview struct {
	VersionID  string `json:"versionId"`
	TemplateID string `json:"templateId"`
	HTML       string `json:"html"`
}

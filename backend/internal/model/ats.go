package model

import "time"

type ATSCheck struct {
	ID               string         `json:"id"`
	ResumeVersionID  string         `json:"resumeVersionId"`
	JobDescriptionID string         `json:"jobDescriptionId,omitempty"`
	Score            float64        `json:"score"`
	Result           ATSCheckResult `json:"result"`
	CreatedAt        time.Time      `json:"createdAt"`
}

type ATSCheckResult struct {
	ID              string          `json:"id"`
	ResumeVersionID string          `json:"resumeVersionId"`
	Score           float64         `json:"score"`
	KeywordCoverage KeywordCoverage `json:"keywordCoverage"`
	FormatRisks     []ATSRisk       `json:"formatRisks"`
	ContentRisks    []ATSRisk       `json:"contentRisks"`
	Suggestions     []string        `json:"suggestions"`
}

type KeywordCoverage struct {
	Total        int      `json:"total"`
	Matched      int      `json:"matched"`
	Missing      []string `json:"missing"`
	CoverageRate float64  `json:"coverageRate"`
}

type ATSRisk struct {
	Level      string `json:"level"`
	Category   string `json:"category"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
}

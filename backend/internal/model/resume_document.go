package model

import (
	"time"
)

type ResumeDocument struct {
	ID               string         `json:"id"`
	UserID           string         `json:"userId,omitempty"`
	Title            string         `json:"title"`
	SourceType       string         `json:"sourceType"`
	OriginalText     string         `json:"originalText,omitempty"`
	CurrentVersionID string         `json:"currentVersionId,omitempty"`
	CurrentVersion   *ResumeVersion `json:"currentVersion,omitempty"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
}

type ResumeVersion struct {
	ID               string        `json:"id"`
	ResumeID         string        `json:"resumeId"`
	VersionName      string        `json:"versionName"`
	TargetRole       string        `json:"targetRole,omitempty"`
	TargetCompany    string        `json:"targetCompany,omitempty"`
	JobDescriptionID string        `json:"jobDescriptionId,omitempty"`
	AnalysisTaskID   string        `json:"analysisTaskId,omitempty"`
	MatchScore       float64       `json:"matchScore"`
	ContentJSON      ResumeContent `json:"contentJson"`
	ContentMarkdown  string        `json:"contentMarkdown"`
	CreatedAt        time.Time     `json:"createdAt"`
	UpdatedAt        time.Time     `json:"updatedAt"`
}

type JobDescription struct {
	ID         string         `json:"id"`
	Title      string         `json:"title,omitempty"`
	Company    string         `json:"company,omitempty"`
	RawText    string         `json:"rawText"`
	ParsedJSON map[string]any `json:"parsedJson,omitempty"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
}

type ResumeContent struct {
	Basic        BasicInfo           `json:"basic"`
	Summary      string              `json:"summary"`
	Skills       []SkillGroup        `json:"skills"`
	Experiences  []WorkExperience    `json:"experiences"`
	Projects     []ProjectExperience `json:"projects"`
	Education    []EducationItem     `json:"education"`
	Certificates []CertificateItem   `json:"certificates,omitempty"`
}

type BasicInfo struct {
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Location string `json:"location,omitempty"`
	Website  string `json:"website,omitempty"`
	GitHub   string `json:"github,omitempty"`
	LinkedIn string `json:"linkedin,omitempty"`
}

type SkillGroup struct {
	Category string   `json:"category"`
	Items    []string `json:"items"`
}

type WorkExperience struct {
	ID        string   `json:"id"`
	Company   string   `json:"company"`
	Title     string   `json:"title"`
	StartDate string   `json:"startDate"`
	EndDate   string   `json:"endDate,omitempty"`
	Location  string   `json:"location,omitempty"`
	Bullets   []string `json:"bullets"`
}

type ProjectExperience struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Role      string   `json:"role,omitempty"`
	StartDate string   `json:"startDate,omitempty"`
	EndDate   string   `json:"endDate,omitempty"`
	TechStack []string `json:"techStack"`
	Bullets   []string `json:"bullets"`
}

type EducationItem struct {
	ID        string   `json:"id"`
	School    string   `json:"school"`
	Degree    string   `json:"degree,omitempty"`
	Major     string   `json:"major,omitempty"`
	StartDate string   `json:"startDate,omitempty"`
	EndDate   string   `json:"endDate,omitempty"`
	Bullets   []string `json:"bullets,omitempty"`
}

type CertificateItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Issuer string `json:"issuer,omitempty"`
	Date   string `json:"date,omitempty"`
}

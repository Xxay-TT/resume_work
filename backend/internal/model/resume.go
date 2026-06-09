package model

type ResumeInput struct {
	ResumeText     string   `json:"resumeText" binding:"required"`
	JobDescription string   `json:"jobDescription" binding:"required"`
	Language       string   `json:"language" binding:"required,oneof=zh en"`
	Goals          []string `json:"goals"`
	ResumeID       string   `json:"resumeId"`
	BaseVersionID  string   `json:"baseVersionId"`
	TargetJDIDs    []string `json:"targetJdIds"`
}

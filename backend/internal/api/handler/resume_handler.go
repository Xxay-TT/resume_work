package handler

import (
	"errors"
	"net/http"
	"regexp"

	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type ResumeHandler struct {
	service *service.ResumeService
}

func NewResumeHandler(resumeService *service.ResumeService) *ResumeHandler {
	return &ResumeHandler{service: resumeService}
}

func (h *ResumeHandler) CreateResume(c *gin.Context) {
	var req service.CreateResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resume, err := h.service.CreateResume(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resume)
}

func (h *ResumeHandler) GetResume(c *gin.Context) {
	resume, err := h.service.GetResume(c.Request.Context(), c.Param("resumeId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if resume == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "resume not found"})
		return
	}
	c.JSON(http.StatusOK, resume)
}

func (h *ResumeHandler) ListVersions(c *gin.Context) {
	versions, err := h.service.ListVersions(c.Request.Context(), c.Param("resumeId"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": versions})
}

func (h *ResumeHandler) CreateVersion(c *gin.Context) {
	var req service.CreateVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	version, err := h.service.CreateVersion(c.Request.Context(), c.Param("resumeId"), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, version)
}

func (h *ResumeHandler) GetVersion(c *gin.Context) {
	version, err := h.service.GetVersion(c.Request.Context(), c.Param("versionId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if version == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "resume version not found"})
		return
	}
	c.JSON(http.StatusOK, version)
}

func (h *ResumeHandler) UpdateVersion(c *gin.Context) {
	var req service.UpdateVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	version, err := h.service.UpdateVersion(c.Request.Context(), c.Param("versionId"), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, version)
}

func (h *ResumeHandler) DuplicateVersion(c *gin.Context) {
	var req service.DuplicateVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	version, err := h.service.DuplicateVersion(c.Request.Context(), c.Param("versionId"), req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, version)
}

func (h *ResumeHandler) SetCurrentVersion(c *gin.Context) {
	resume, err := h.service.SetCurrentVersion(c.Request.Context(), c.Param("versionId"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, resume)
}

func (h *ResumeHandler) AdoptAnalysis(c *gin.Context) {
	taskID := c.Param("taskId")
	if !isUUID(taskID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "taskId must be a UUID from a real analysis task"})
		return
	}
	var req service.AdoptAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := h.service.AdoptAnalysis(c.Request.Context(), taskID, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response)
}

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func isUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

func (h *ResumeHandler) RenderMarkdown(c *gin.Context) {
	var content model.ResumeContent
	if err := c.ShouldBindJSON(&content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, service.RenderMarkdownResponse{
		ContentMarkdown: service.RenderResumeMarkdown(content),
	})
}

func writeServiceError(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

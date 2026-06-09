package handler

import (
	"errors"
	"net/http"

	atsservice "resume-agent/backend/internal/ats"
	exportservice "resume-agent/backend/internal/export"
	templateservice "resume-agent/backend/internal/template"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Stage3Handler struct {
	ats       *atsservice.Service
	templates *templateservice.Service
	exports   *exportservice.Service
}

func NewStage3Handler(ats *atsservice.Service, templates *templateservice.Service, exports *exportservice.Service) *Stage3Handler {
	return &Stage3Handler{ats: ats, templates: templates, exports: exports}
}

func (h *Stage3Handler) CheckATS(c *gin.Context) {
	var req atsservice.CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.ats.Check(c.Request.Context(), req)
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Stage3Handler) GetATSCheck(c *gin.Context) {
	result, err := h.ats.Get(c.Request.Context(), c.Param("checkId"))
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	if result == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ats check not found"})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Stage3Handler) ListTemplates(c *gin.Context) {
	templates, err := h.templates.List(c.Request.Context())
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": templates})
}

func (h *Stage3Handler) GetTemplate(c *gin.Context) {
	template, err := h.templates.Get(c.Request.Context(), c.Param("templateId"))
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	if template == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "resume template not found"})
		return
	}
	c.JSON(http.StatusOK, template)
}

func (h *Stage3Handler) ApplyTemplate(c *gin.Context) {
	var req templateservice.ApplyTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	preview, err := h.templates.Apply(c.Request.Context(), c.Param("versionId"), req)
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	c.JSON(http.StatusOK, preview)
}

func (h *Stage3Handler) Preview(c *gin.Context) {
	templateID := c.Query("templateId")
	if templateID == "" {
		templateID = "ats-simple"
	}
	preview, err := h.templates.Preview(c.Request.Context(), c.Param("versionId"), templateID)
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	c.JSON(http.StatusOK, preview)
}

func (h *Stage3Handler) CreateExport(c *gin.Context) {
	var req exportservice.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := h.exports.Create(c.Request.Context(), req)
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, response)
}

func (h *Stage3Handler) GetExport(c *gin.Context) {
	file, err := h.exports.Get(c.Request.Context(), c.Param("exportId"))
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	if file == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "export file not found"})
		return
	}
	c.JSON(http.StatusOK, file)
}

func (h *Stage3Handler) DownloadExport(c *gin.Context) {
	file, data, err := h.exports.Read(c.Request.Context(), c.Param("exportId"))
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	contentType := "application/octet-stream"
	if file.Format == "pdf" {
		contentType = "application/pdf"
	} else if file.Format == "docx" {
		contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	c.Header("Content-Disposition", `attachment; filename="`+file.FileName+`"`)
	c.Data(http.StatusOK, contentType, data)
}

func (h *Stage3Handler) ListExportsByVersion(c *gin.Context) {
	files, err := h.exports.ListByVersion(c.Request.Context(), c.Param("versionId"))
	if err != nil {
		writeStage3Error(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": files})
}

func writeStage3Error(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

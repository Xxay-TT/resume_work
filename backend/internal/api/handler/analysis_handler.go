package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"resume-agent/backend/internal/agent"
	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/service"
	"resume-agent/backend/internal/stream"

	"github.com/gin-gonic/gin"
)

type AnalysisHandler struct {
	service *service.AnalysisService
	broker  *stream.Broker
}

func NewAnalysisHandler(analysisService *service.AnalysisService, broker *stream.Broker) *AnalysisHandler {
	return &AnalysisHandler{service: analysisService, broker: broker}
}

func (h *AnalysisHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *AnalysisHandler) Start(c *gin.Context) {
	var input model.ResumeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	taskID, err := h.service.StartAsync(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"runId": taskID, "taskId": taskID, "runType": model.RunTypeAnalysis})
}

func (h *AnalysisHandler) Run(c *gin.Context) {
	var input model.ResumeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.RunSync(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AnalysisHandler) Get(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.service.Get(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	if task.Result != nil {
		task.Result.AttachRun(*task)
		c.JSON(http.StatusOK, task.Result)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"runId":               task.ID,
		"taskId":              task.ID,
		"runType":             task.RunType,
		"status":              task.Status,
		"resumeId":            task.ResumeID,
		"baseVersionId":       task.BaseVersionID,
		"targetJdIds":         task.TargetJDIDs,
		"generatedVersionIds": task.GeneratedVersionIDs,
		"questions":           task.Questions,
		"answers":             task.Answers,
		"errorMessage":        task.ErrorMessage,
		"createdAt":           task.CreatedAt,
		"updatedAt":           task.UpdatedAt,
	})
}

func (h *AnalysisHandler) List(c *gin.Context) {
	runs, err := h.service.List(c.Request.Context(), model.AgentRunFilter{
		Status:   c.Query("status"),
		RunType:  c.Query("type"),
		ResumeID: c.Query("resumeId"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": runs})
}

func (h *AnalysisHandler) DownloadReport(c *gin.Context) {
	data, filename, err := h.service.ExportReportPDF(c.Request.Context(), c.Param("taskId"))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAnalysisTaskNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrAnalysisReportUnusable):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Data(http.StatusOK, "application/pdf", data)
}

func (h *AnalysisHandler) Stream(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := h.service.Get(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	stream.WriteHeaders(c.Writer)

	ctx := c.Request.Context()
	pubsub := h.broker.Subscribe(ctx, taskID)
	defer pubsub.Close()

	history, err := h.broker.History(ctx, taskID)
	if err == nil {
		for _, event := range history {
			if writeErr := stream.WriteEvent(c.Writer, event); writeErr != nil {
				return
			}
		}
	}

	if isTerminal(task.Status) {
		h.writeTerminalEvent(ctx, c.Writer, task)
		return
	}

	channel := pubsub.Channel()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := stream.WriteEvent(c.Writer, stream.EventEnvelope{Event: "heartbeat", TaskID: taskID, Data: []byte(`{"status":"ok"}`)}); err != nil {
				return
			}
		case msg := <-channel:
			if msg == nil {
				return
			}
			var event stream.EventEnvelope
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}
			if err := stream.WriteEvent(c.Writer, event); err != nil {
				return
			}
			if event.Event == string(agent.EventTaskCompleted) || event.Event == string(agent.EventTaskFailed) {
				return
			}
		}
	}
}

func (h *AnalysisHandler) writeTerminalEvent(ctx context.Context, w http.ResponseWriter, task *model.AnalysisTask) {
	if task.Status == model.StatusCompleted && task.Result != nil {
		data, _ := json.Marshal(task.Result)
		_ = stream.WriteEvent(w, stream.EventEnvelope{Event: string(agent.EventTaskCompleted), TaskID: task.ID, Data: data})
		return
	}
	if task.Status == model.StatusFailed {
		data, _ := json.Marshal(map[string]string{"error": task.ErrorMessage})
		_ = stream.WriteEvent(w, stream.EventEnvelope{Event: string(agent.EventTaskFailed), TaskID: task.ID, Data: data})
		return
	}
	_ = ctx
}

func isTerminal(status model.AnalysisStatus) bool {
	return status == model.StatusCompleted || status == model.StatusFailed
}

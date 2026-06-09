package api

import (
	"context"
	"log"
	"net/http"

	"resume-agent/backend/internal/agent"
	"resume-agent/backend/internal/api/handler"
	"resume-agent/backend/internal/config"
	"resume-agent/backend/internal/llm"
	"resume-agent/backend/internal/repository"
	"resume-agent/backend/internal/service"
	"resume-agent/backend/internal/stream"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func NewRouter(cfg *config.Config, db *pgxpool.Pool, redisClient *redis.Client) *gin.Engine {
	if cfg.AppEnv == "local" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), requestSizeLimit(cfg.RequestMaxBytes), cors())

	analysisRepo := repository.NewAnalysisRepository(db)
	llmLogRepo := repository.NewLLMLogRepository(db)
	resumeRepo := repository.NewResumeRepository(db)
	broker := stream.NewBroker(redisClient)
	provider := llm.NewOpenAIProvider(cfg.OpenAIAPIKey, cfg.OpenAIBaseURL, cfg.OpenAIModel, cfg.LLMTimeout)
	log.Printf("analysis LLM provider enabled base_url=%s model=%s", cfg.OpenAIBaseURL, cfg.OpenAIModel)
	orchestrator := agent.NewOrchestrator(provider, llmLogRepo, func(ctx context.Context, event agent.ProgressEvent) {
		broker.Publish(ctx, event.TaskID, event.Event, event.Data)
	})
	analysisService := service.NewAnalysisService(analysisRepo, orchestrator, broker)
	resumeService := service.NewResumeService(resumeRepo, analysisRepo)
	analysisHandler := handler.NewAnalysisHandler(analysisService, broker)
	resumeHandler := handler.NewResumeHandler(resumeService)

	router.GET("/healthz", analysisHandler.Health)

	v1 := router.Group("/api/v1")
	{
		analysis := v1.Group("/analysis")
		{
			analysis.POST("/start", analysisHandler.Start)
			analysis.POST("/run", analysisHandler.Run)
			analysis.GET("", analysisHandler.List)
			analysis.GET("/:taskId/report.pdf", analysisHandler.DownloadReport)
			analysis.GET("/:taskId", analysisHandler.Get)
			analysis.GET("/:taskId/stream", analysisHandler.Stream)
			analysis.POST("/:taskId/adopt", resumeHandler.AdoptAnalysis)
		}

		resumes := v1.Group("/resumes")
		{
			resumes.POST("", resumeHandler.CreateResume)
			resumes.GET("/:resumeId", resumeHandler.GetResume)
			resumes.GET("/:resumeId/versions", resumeHandler.ListVersions)
			resumes.POST("/:resumeId/versions", resumeHandler.CreateVersion)
		}

		versions := v1.Group("/resume-versions")
		{
			versions.GET("/:versionId", resumeHandler.GetVersion)
			versions.PUT("/:versionId", resumeHandler.UpdateVersion)
			versions.POST("/:versionId/duplicate", resumeHandler.DuplicateVersion)
			versions.POST("/:versionId/set-current", resumeHandler.SetCurrentVersion)
			versions.POST("/render-markdown", resumeHandler.RenderMarkdown)
		}
	}

	return router
}

func requestSizeLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

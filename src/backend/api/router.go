package api

import (
	"rule-config-workbench/engine"
	"rule-config-workbench/store"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(pg *store.PostgresStore, redis *store.RedisStore, port, apiKey string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.Use(RequestLogger())
	r.Use(RateLimiter())
	r.Use(CORS())
	r.Use(RequestID())
	r.Use(ErrorHandler())

	h := NewHandlers(pg, redis)

	r.Use(func(c *gin.Context) {
		c.Set("handlers", h)
		c.Set("pgStore", pg)
		c.Set("redisStore", redis)
		c.Next()
	})

	r.GET("/health", HealthCheck)
	r.GET("/ready", ReadyCheck)

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	if apiKey != "" {
		v1.Use(APIKeyAuth(apiKey))
	}
	{
		v1.POST("/rules", CreateRule)
		v1.GET("/rules", ListRules)
		v1.GET("/rules/:id", GetRule)
		v1.PUT("/rules/:id", UpdateRule)
		v1.DELETE("/rules/:id", DeleteRule)
		v1.GET("/rules/conflicts", GetRuleConflicts)
		v1.POST("/rules/explain", ExplainRule)
		v1.POST("/rules/import", ImportRules)
		v1.GET("/rules/export", ExportRules)
		v1.GET("/rules/:id/versions", GetVersions)
		v1.POST("/rules/:id/version", CreateVersion)
		v1.GET("/audit-logs", GetAuditLogs)
	}

	_ = engine.Explain // ensure engine package is linked
	_ = engine.DetectAllConflicts

	return r
}
package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"officecom/backend/internal/httpapi/response"
)

// Health — общая проверка API и доступности базы данных.
func Health(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if db == nil {
			response.JSON(c, http.StatusServiceUnavailable, map[string]any{
				"status":   "unhealthy",
				"service":  "officecom-api",
				"database": "not_configured",
				"time":     time.Now().UTC().Format(time.RFC3339),
			})
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			response.JSON(c, http.StatusServiceUnavailable, map[string]any{
				"status":   "unhealthy",
				"service":  "officecom-api",
				"database": "unavailable",
				"time":     time.Now().UTC().Format(time.RFC3339),
			})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			response.JSON(c, http.StatusServiceUnavailable, map[string]any{
				"status":   "unhealthy",
				"service":  "officecom-api",
				"database": "unreachable",
				"time":     time.Now().UTC().Format(time.RFC3339),
			})
			return
		}

		response.JSON(c, http.StatusOK, map[string]any{
			"status":   "ok",
			"service":  "officecom-api",
			"database": "ok",
			"time":     time.Now().UTC().Format(time.RFC3339),
		})
	}
}

// Healthz — liveness-проба: процесс жив и HTTP-сервер отвечает.
func Healthz(c *gin.Context) {
	response.JSON(c, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "officecom-api",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

// Readyz — readiness-проба: проверяет доступность PostgreSQL.
func Readyz(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if db == nil {
			response.JSON(c, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"reason": "database is not configured",
			})
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			response.JSON(c, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"reason": "database handle is unavailable",
			})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			response.JSON(c, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"reason": "database is unreachable",
			})
			return
		}

		response.JSON(c, http.StatusOK, map[string]string{"status": "ready"})
	}
}

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/httpapi/response"
)

// NotImplemented — временный обработчик подготовленных бизнес-эндпоинтов.
func NotImplemented(c *gin.Context) {
	response.Error(
		c,
		http.StatusNotImplemented,
		"not_implemented",
		"Эндпоинт подготовлен, но ещё не реализован",
	)
}

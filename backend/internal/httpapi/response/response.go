// Package response содержит единый формат JSON-ответов и ошибок API.
package response

import (
	"github.com/gin-gonic/gin"
)

const requestIDHeader = "X-Request-ID"

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type errorEnvelope struct {
	Error     errorBody `json:"error"`
	RequestID string    `json:"request_id,omitempty"`
}

// JSON отправляет JSON-ответ с указанным статусом.
func JSON(c *gin.Context, status int, payload any) {
	if payload == nil {
		c.Status(status)
		return
	}
	c.JSON(status, payload)
}

// Error отправляет ошибку в едином конверте с request_id и прерывает цепочку
// обработчиков Gin.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorEnvelope{
		Error:     errorBody{Code: code, Message: message},
		RequestID: c.Writer.Header().Get(requestIDHeader),
	})
}

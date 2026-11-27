package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/httpapi/response"
)

// Recoverer перехватывает паники, логирует стек и отдаёт 500 в JSON.
func Recoverer(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}

			log.Error("panic recovered",
				"error", rec,
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"request_id", GetRequestID(c),
				"stack", string(debug.Stack()),
			)

			response.Error(
				c,
				http.StatusInternalServerError,
				"internal_error",
				"Внутренняя ошибка сервера",
			)
		}()

		c.Next()
	}
}

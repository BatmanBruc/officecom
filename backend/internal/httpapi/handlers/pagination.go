package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
)

func parseListPagination(c *gin.Context) (repository.Page, int, int, bool) {
	pageNumber := 1
	limit := 20

	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "page должен быть положительным числом")
			return repository.Page{}, 0, 0, false
		}
		pageNumber = parsed
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "limit должен быть от 1 до 100")
			return repository.Page{}, 0, 0, false
		}
		limit = parsed
	}

	return repository.Page{Limit: limit, Offset: (pageNumber - 1) * limit}, pageNumber, limit, true
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	parsed, err := uuid.Parse(c.Param(name))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", name+" должен быть UUID")
		return uuid.Nil, false
	}
	return parsed, true
}

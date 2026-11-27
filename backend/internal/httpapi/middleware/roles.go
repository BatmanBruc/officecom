package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
)

// RequireRole пропускает только пользователей с одной из указанных ролей.
// Должен идти после Auth.
func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		claims, ok := CurrentClaims(c)
		if !ok {
			unauthorized(c)
			return
		}

		if _, ok := allowed[claims.Role]; !ok {
			response.Error(
				c,
				http.StatusForbidden,
				"forbidden",
				"Недостаточно прав для этого действия",
			)
			return
		}

		c.Next()
	}
}

// RequireClient — только клиент.
func RequireClient() gin.HandlerFunc {
	return RequireRole(domain.RoleClient)
}

// RequireEngineer — только инженер.
func RequireEngineer() gin.HandlerFunc {
	return RequireRole(domain.RoleEngineer)
}

// RequireManager — менеджер и администратор (администратор — суперпользователь).
func RequireManager() gin.HandlerFunc {
	return RequireRole(domain.RoleManager, domain.RoleAdmin)
}

// RequireAdmin — только администратор.
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(domain.RoleAdmin)
}

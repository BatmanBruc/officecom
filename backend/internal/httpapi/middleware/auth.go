package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/httpapi/response"
)

const claimsContextKey = "auth_claims"

// Auth проверяет Bearer access-токен и кладёт claims в контекст Gin.
func Auth(tokens *auth.Manager) gin.HandlerFunc {
	if tokens == nil {
		panic("middleware.Auth: token manager is nil")
	}

	return func(c *gin.Context) {
		rawToken, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c)
			return
		}

		claims, err := tokens.ParseAccess(rawToken)
		if err != nil {
			unauthorized(c)
			return
		}

		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

// CurrentClaims возвращает claims текущего авторизованного пользователя.
func CurrentClaims(c *gin.Context) (*auth.Claims, bool) {
	value, exists := c.Get(claimsContextKey)
	if !exists {
		return nil, false
	}
	claims, ok := value.(*auth.Claims)
	return claims, ok
}

func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func unauthorized(c *gin.Context) {
	c.Header("WWW-Authenticate", `Bearer realm="officecom"`)
	response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
}

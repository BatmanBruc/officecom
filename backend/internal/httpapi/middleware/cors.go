package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORS настраивает кросс-доменные запросы для фронтенда и Capacitor WebView.
//
// gin-contrib/cors принимает только http(s)-origins и "*". Схема capacitor://
// отфильтровывается, чтобы наличие мобильного origin в конфиге не роняло API;
// для Capacitor нужен отдельный CORS-адаптер на уровне WebView/прокси.
func CORS(origins []string) gin.HandlerFunc {
	allowed := make([]string, 0, len(origins))
	for _, origin := range origins {
		origin = strings.TrimSpace(origin)
		if origin == "*" ||
			strings.HasPrefix(origin, "http://") ||
			strings.HasPrefix(origin, "https://") {
			allowed = append(allowed, origin)
		}
	}
	if len(allowed) == 0 {
		allowed = []string{"http://localhost:5173"}
	}

	return cors.New(cors.Config{
		AllowOrigins: allowed,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPatch,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposeHeaders:    []string{RequestIDHeader},
		AllowCredentials: false,
		MaxAge:           5 * time.Minute,
	})
}

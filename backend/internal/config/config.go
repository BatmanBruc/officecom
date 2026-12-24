package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config — конфигурация приложения, читается из переменных окружения.
// Для локальной разработки поддерживается файл .env (см. .env.example).
type Config struct {
	Env      string
	HTTPAddr string

	DatabaseURL string

	// CORSOrigins — источники, которым разрешены запросы к API.
	// Для Capacitor добавляются capacitor://localhost и https://localhost.
	CORSOrigins []string

	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	// PasswordResetTTL — время жизни одноразового токена сброса пароля.
	PasswordResetTTL time.Duration

	// TokenCleanupInterval — период очистки истёкших refresh/reset-токенов.
	// 0 отключает фоновую очистку.
	TokenCleanupInterval time.Duration

	// UploadOrdersURL и UploadInterval — импорт заказов с внешнего HTTP-сервера.
	UploadOrdersURL string
	UploadInterval  time.Duration
	// UploadNomenclatureURL и UploadNomenclatureInterval — импорт номенклатуры.
	UploadNomenclatureURL      string
	UploadNomenclatureInterval time.Duration

	// PublicBaseURL — адрес фронтенда для формирования публичных ссылок.
	PublicBaseURL string

	LogLevel slog.Level
}

// Load читает .env (если есть) и переменные окружения, проверяет обязательные
// значения и возвращает готовую конфигурацию.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Env:                  env("APP_ENV", "development"),
		HTTPAddr:             env("HTTP_ADDR", ":8080"),
		DatabaseURL:          strings.TrimSpace(os.Getenv("DATABASE_URL")),
		CORSOrigins:          splitCSV(env("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:5175,http://127.0.0.1:5175,http://localhost,https://localhost")),
		JWTSecret:            strings.TrimSpace(os.Getenv("JWT_SECRET")),
		AccessTokenTTL:       duration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTokenTTL:      duration("JWT_REFRESH_TTL", 30*24*time.Hour),
		PasswordResetTTL:     duration("PASSWORD_RESET_TTL", time.Hour),
		TokenCleanupInterval: duration("TOKEN_CLEANUP_INTERVAL", time.Hour),
		UploadOrdersURL:      env("UPLOAD_ORDERS_URL", "http://localhost:8282/uploadOrders"),
		UploadInterval:       duration("UPLOAD_INTERVAL", 30*time.Second),
		UploadNomenclatureURL: env(
			"UPLOAD_NOMENCLATURE_URL",
			"http://localhost:8282/uploadNomenclature",
		),
		UploadNomenclatureInterval: duration("UPLOAD_NOMENCLATURE_INTERVAL", 5*time.Minute),
		PublicBaseURL:              strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:5173"), "/"),
		LogLevel:                   logLevel(env("LOG_LEVEL", "info")),
	}

	var problems []string
	if cfg.DatabaseURL == "" {
		problems = append(problems, "DATABASE_URL is required (copy .env.example to .env)")
	}
	if cfg.JWTSecret == "" {
		problems = append(problems, "JWT_SECRET is required (copy .env.example to .env)")
	}
	if cfg.Env == "production" && len(cfg.JWTSecret) > 0 && len(cfg.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be at least 32 characters in production")
	}
	if len(problems) > 0 {
		return nil, errors.New(strings.Join(problems, "; "))
	}

	return cfg, nil
}

// IsProduction сообщает, запущено ли приложение в production-окружении.
func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func duration(key string, fallback time.Duration) time.Duration {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func logLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func splitCSV(raw string) []string {
	var result []string
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

// DSNForLogger маскирует пароль в строке подключения для логов.
func (c *Config) DSNForLogger() string {
	if c.DatabaseURL == "" {
		return ""
	}
	if at := strings.LastIndex(c.DatabaseURL, "@"); at != -1 {
		if scheme := strings.Index(c.DatabaseURL, "://"); scheme != -1 {
			return c.DatabaseURL[:scheme+3] + "***" + c.DatabaseURL[at:]
		}
	}
	return "***"
}

// MaxOpenConns / MaxIdleConns можно переопределить окружением.
func (c *Config) MaxOpenConns() int {
	return intEnv("DB_MAX_OPEN_CONNS", 25)
}

// MaxIdleConns — размер idle-пула.
func (c *Config) MaxIdleConns() int {
	return intEnv("DB_MAX_IDLE_CONNS", 5)
}

func intEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

// String возвращает краткое описание конфигурации без секретов.
func (c *Config) String() string {
	return fmt.Sprintf("env=%s addr=%s db=%s", c.Env, c.HTTPAddr, c.DSNForLogger())
}

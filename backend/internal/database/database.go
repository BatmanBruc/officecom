package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"officecom/backend/internal/config"
	"officecom/backend/internal/domain"
)

// Open открывает пул подключений к PostgreSQL и проверяет доступность БД.
func Open(ctx context.Context, cfg *config.Config, log *slog.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger:         gormlogger.Default.LogMode(gormlogger.Warn),
		TranslateError: true,
		NowFunc:        func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns())
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns())
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	log.Info("database connected", "dsn", cfg.DSNForLogger())
	return db, nil
}

// Migrate применяет схему GORM (AutoMigrate).
//
// На этапе проектирования этого достаточно; перед production схему нужно
// перевести на версионированные SQL-миграции.
func Migrate(ctx context.Context, db *gorm.DB) error {
	if err := db.WithContext(ctx).AutoMigrate(
		&domain.Service{},
		&domain.User{},
		&domain.RefreshToken{},
		&domain.Order{},
		&domain.OrderItem{},
		&domain.OrderStatusHistory{},
		&domain.Notification{},
		&domain.PasswordResetToken{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	// Переход со старого users.full_name на отдельные ФИО.
	if db.Migrator().HasColumn(&domain.User{}, "full_name") {
		if err := db.WithContext(ctx).Exec(
			`UPDATE users
			 SET first_name = full_name
			 WHERE (first_name IS NULL OR first_name = '')
			   AND (last_name IS NULL OR last_name = '')`,
		).Error; err != nil {
			return fmt.Errorf("migrate user full_name: %w", err)
		}
		if err := db.WithContext(ctx).Migrator().DropColumn(&domain.User{}, "full_name"); err != nil {
			return fmt.Errorf("drop users.full_name: %w", err)
		}
	}

	return nil
}

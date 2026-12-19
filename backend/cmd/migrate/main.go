package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"officecom/backend/internal/config"
	"officecom/backend/internal/database"
	"officecom/backend/internal/logging"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logging.New(cfg)
	slog.SetDefault(log)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg, log)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if err := database.Migrate(ctx, db); err != nil {
		return err
	}

	log.Info("database migrated", "tables", "users, services, engineer_task_type_competencies, products, actions, equipment_types, equipment_type_fields, equipment_field_options, equipment, client_equipment, tasks, orders, order_items, order_equipments, order_status_histories, notifications, password_reset_tokens, refresh_tokens")
	return nil
}

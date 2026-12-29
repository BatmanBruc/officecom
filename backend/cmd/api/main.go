package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/config"
	"officecom/backend/internal/database"
	"officecom/backend/internal/httpapi/router"
	"officecom/backend/internal/importer"
	"officecom/backend/internal/logging"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped with error", "error", err)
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
	log.Info("starting officecom api", "env", cfg.Env, "addr", cfg.HTTPAddr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg, log)
	if err != nil {
		return err
	}

	repos := repository.New(db)
	catalogService := service.NewCatalogService(repos.Services).WithTaskTypes(repos.TaskTypes)
	productService := service.NewProductService(repos.Products, repos.EquipmentTypes)
	actionService := service.NewActionService(repos.Actions)
	equipmentService := service.NewEquipmentService(repos.EquipmentTypes, repos.Equipment).
		WithClientEquipment(repos.ClientEquipment).
		WithDictionaries(repos.Dictionaries).
		WithExemplars(repos.EquipmentExemplars)
	clientEquipmentService := service.NewClientEquipmentService(
		repos.ClientEquipment,
		repos.Equipment,
		repos.Users,
	)
	cashRegisterModelService := service.NewCashRegisterModelService(repos.CashRegisterModels)
	dictionaryService := service.NewDictionaryService(repos.Dictionaries)
	taskService := service.NewTaskService(
		repos.Tasks,
		repos.Orders,
		repos.Services,
		repos.Products,
		repos.Users,
		repos.ClientEquipment,
		repos.TaskTypes,
	).WithReturns(repos.Returns).
		WithEvents(repos.TaskEvents).
		WithEquipment(repos.Equipment).
		WithEquipmentTypes(repos.EquipmentTypes)
	taskTypeService := service.NewTaskTypeService(
		repos.TaskTypes,
		repos.Services,
		repos.EquipmentTypes,
	)
	barcodeService := service.NewBarcodeService(db)
	orderService := service.NewOrderService(
		repos.Orders,
		repos.Users,
		repos.Services,
		repos.Competencies,
		taskService,
	).WithProducts(repos.Products).
		WithEquipment(repos.Equipment, repos.ClientEquipment).
		WithEquipmentTypes(repos.EquipmentTypes).
		WithBarcodes(barcodeService).
		WithReturns(repos.Returns).
		WithTasks(repos.Tasks)
	attachmentService := service.NewAttachmentService(
		repos.Attachments,
		orderService,
		taskService,
		repos.Users,
		cfg.AttachmentsDir,
	)
	orderService.WithAttachments(attachmentService)
	taskService.WithAttachments(attachmentService)
	tokens := auth.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	userService := service.NewUserService(
		tokens,
		repos.Users,
		repos.RefreshTokens,
		repos.PasswordResetTokens,
		repos.Competencies,
		cfg.RefreshTokenTTL,
		cfg.PasswordResetTTL,
	)

	tokenCleaner := service.NewTokenCleaner(
		repos.RefreshTokens,
		repos.PasswordResetTokens,
		cfg.TokenCleanupInterval,
		log,
	)
	go tokenCleaner.Run(ctx)

	uploadImporter := importer.New(db, cfg.UploadOrdersURL, cfg.UploadInterval, log)
	go uploadImporter.Run(ctx)
	nomenclatureImporter := importer.NewNomenclature(
		db,
		cfg.UploadNomenclatureURL,
		log,
		barcodeService,
	)

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: router.New(cfg, db, log, router.Dependencies{
			Auth:               tokens,
			AuthService:        userService,
			UserManagement:     userService,
			Catalog:            catalogService,
			Orders:             orderService,
			OrderClaim:         orderService,
			Products:           productService,
			Actions:            actionService,
			Equipment:          equipmentService,
			Dictionaries:       dictionaryService,
			CashRegisterModels: cashRegisterModelService,
			ClientEquipment:    clientEquipmentService,
			Tasks:              taskService,
			TaskTypes:          taskTypeService,
			Attachments:        attachmentService,
			Barcodes:           barcodeService,
			NomenclatureImport: nomenclatureImporter,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-serverErr:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Info("server stopped")
	return nil
}

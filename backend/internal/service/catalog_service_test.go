package service_test

import (
	"context"
	"errors"
	"testing"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/service"
)

func newCatalogEnv() (*service.CatalogService, *fakeServiceRepo) {
	repo := newFakeServiceRepo()
	return service.NewCatalogService(repo), repo
}

func validServiceOptions() domain.ServiceOptions {
	return domain.ServiceOptions{
		{
			Key:      "model",
			Label:    "Модель",
			Type:     domain.OptionTypeSelect,
			Required: true,
			Choices: []domain.ServiceOptionChoice{
				{Value: "standard", Label: "Стандарт"},
				{Value: "premium", Label: "Премиум", PriceDelta: 15000},
			},
		},
	}
}

func TestCatalogCreateAndList(t *testing.T) {
	catalog, _ := newCatalogEnv()

	active, err := catalog.CreateService(context.Background(), service.CreateServiceInput{
		ActorRole:   domain.RoleManager,
		Slug:        "cartridge-refill",
		Name:        "Заправка картриджа",
		BasePrice:   100000,
		Options:     validServiceOptions(),
		IsActive:    boolPointer(true),
		SortOrder:   10,
		Description: "Лазерные картриджи",
	})
	if err != nil {
		t.Fatalf("create active service: %v", err)
	}
	if active.Currency != "RUB" || !active.IsActive {
		t.Fatalf("service = %+v", active)
	}

	inactive, err := catalog.CreateService(context.Background(), service.CreateServiceInput{
		ActorRole: domain.RoleAdmin,
		Slug:      "old-service",
		Name:      "Старая услуга",
		BasePrice: 50000,
		IsActive:  boolPointer(false),
	})
	if err != nil {
		t.Fatalf("create inactive service: %v", err)
	}

	clientServices, total, err := catalog.ListServices(context.Background(), service.ListServicesInput{
		ActorRole: domain.RoleClient,
	})
	if err != nil {
		t.Fatalf("client list: %v", err)
	}
	if total != 1 || len(clientServices) != 1 || clientServices[0].ID != active.ID {
		t.Fatalf("client services = %+v, total = %d", clientServices, total)
	}

	managerServices, total, err := catalog.ListServices(context.Background(), service.ListServicesInput{
		ActorRole:       domain.RoleManager,
		IncludeInactive: true,
	})
	if err != nil {
		t.Fatalf("manager list: %v", err)
	}
	if total != 2 || len(managerServices) != 2 {
		t.Fatalf("manager services = %+v, total = %d", managerServices, total)
	}

	if _, err := catalog.GetService(context.Background(), domain.RoleClient, inactive.ID); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("client get inactive error = %v, want ErrNotFound", err)
	}
	if _, err := catalog.GetService(context.Background(), domain.RoleManager, inactive.ID); err != nil {
		t.Fatalf("manager get inactive: %v", err)
	}
}

func TestCatalogValidationAndConflict(t *testing.T) {
	catalog, _ := newCatalogEnv()
	input := service.CreateServiceInput{
		ActorRole: domain.RoleManager,
		Slug:      "cartridge-refill",
		Name:      "Заправка",
		BasePrice: 100000,
	}

	if _, err := catalog.CreateService(context.Background(), input); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := catalog.CreateService(context.Background(), input); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("duplicate error = %v, want ErrConflict", err)
	}

	badSlug := input
	badSlug.Slug = "Плохой Slug"
	if _, err := catalog.CreateService(context.Background(), badSlug); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("bad slug error = %v, want ErrValidation", err)
	}

	badOptions := input
	badOptions.Slug = "bad-options"
	badOptions.Options = domain.ServiceOptions{{Key: "model", Label: "Модель", Type: domain.OptionTypeSelect}}
	if _, err := catalog.CreateService(context.Background(), badOptions); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("bad options error = %v, want ErrValidation", err)
	}

	negativePrice := input
	negativePrice.Slug = "negative"
	negativePrice.BasePrice = -1
	if _, err := catalog.CreateService(context.Background(), negativePrice); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("negative price error = %v, want ErrValidation", err)
	}
}

func TestCatalogUpdate(t *testing.T) {
	catalog, _ := newCatalogEnv()
	created, err := catalog.CreateService(context.Background(), service.CreateServiceInput{
		ActorRole: domain.RoleManager,
		Slug:      "cartridge-refill",
		Name:      "Заправка",
		BasePrice: 100000,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	newName := "Заправка картриджа"
	newPrice := float64(120000)
	newOptions := validServiceOptions()
	updated, err := catalog.UpdateService(context.Background(), service.UpdateServiceInput{
		ActorRole: domain.RoleManager,
		ServiceID: created.ID,
		Name:      &newName,
		BasePrice: &newPrice,
		Options:   &newOptions,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != newName || updated.BasePrice != newPrice || len(updated.Options) != 1 {
		t.Fatalf("updated = %+v", updated)
	}

	if _, err := catalog.UpdateService(context.Background(), service.UpdateServiceInput{
		ActorRole: domain.RoleClient,
		ServiceID: created.ID,
		Name:      &newName,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("client update error = %v, want ErrForbidden", err)
	}

	if _, err := catalog.UpdateService(context.Background(), service.UpdateServiceInput{
		ActorRole: domain.RoleManager,
		ServiceID: created.ID,
	}); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("empty update error = %v, want ErrValidation", err)
	}
}

func boolPointer(value bool) *bool {
	return &value
}

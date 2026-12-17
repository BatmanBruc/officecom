package repository

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"officecom/backend/internal/domain"
)

// Explicit opt-in only. All test tables live in a uniquely named temporary
// schema; every pooled connection uses that schema, never public.
func claimTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TASK_CLAIM_TEST_DSN")
	if dsn == "" {
		t.Skip("set TASK_CLAIM_TEST_DSN for isolated PostgreSQL claim tests")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	schema := "task_claim_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// schema is generated above, not caller-controlled; no public data is touched.
		if err := admin.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
		sqlDB, _ := admin.DB()
		sqlDB.Close()
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := gorm.Open(postgres.Open(u.String()), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB, _ := db.DB(); sqlDB.Close() })
	if err := db.AutoMigrate(&domain.User{}, &domain.Order{}, &domain.Task{}, &domain.TaskEquipment{}, &domain.TaskServiceItem{}, &domain.TaskProductItem{}, &domain.OrderReturn{}, &domain.TaskStatusHistory{}, &domain.OrderStatusHistory{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestTaskClaimPostgres(t *testing.T) {
	db := claimTestDB(t)
	repo := newTaskRepository(db)
	ctx := context.Background()
	seed := func(t *testing.T, status domain.TaskStatus, orderStatus domain.OrderStatus) domain.Task {
		t.Helper()
		order := domain.Order{FulfillmentType: domain.FulfillmentPickup, ID: uuid.New(), Status: orderStatus, Number: strings.ReplaceAll(uuid.NewString(), "-", ""), PublicToken: uuid.NewString()}
		if err := db.Omit(clauseAssociations).Create(&order).Error; err != nil {
			t.Fatal(err)
		}
		task := domain.Task{ID: uuid.New(), OrderID: &order.ID, Status: status}
		if err := db.Omit(clauseAssociations).Create(&task).Error; err != nil {
			t.Fatal(err)
		}
		return task
	}
	t.Run("concurrent claim has one winner and atomic histories", func(t *testing.T) {
		task := seed(t, domain.TaskStatusCreated, domain.OrderStatusFormed)
		start := make(chan struct{})
		results := make(chan error, 2)
		var wg sync.WaitGroup
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); <-start; _, err := repo.Claim(ctx, task.ID, uuid.New()); results <- err }()
		}
		close(start)
		wg.Wait()
		close(results)
		successes, conflicts := 0, 0
		for err := range results {
			if err == nil {
				successes++
			} else if errors.Is(err, ErrConflict) {
				conflicts++
			} else {
				t.Fatal(err)
			}
		}
		if successes != 1 || conflicts != 1 {
			t.Fatalf("successes=%d conflicts=%d", successes, conflicts)
		}
		got, err := repo.FindByID(ctx, task.ID)
		if err != nil || got.EngineerID == nil || got.Status != domain.TaskStatusInProgress {
			t.Fatalf("task=%+v err=%v", got, err)
		}
		var count int64
		db.Model(&domain.TaskStatusHistory{}).Where("task_id = ?", task.ID).Count(&count)
		if count != 1 {
			t.Fatalf("task history=%d", count)
		}
		db.Model(&domain.OrderStatusHistory{}).Where("order_id = ?", task.OrderID).Count(&count)
		if count != 1 {
			t.Fatalf("order history=%d", count)
		}
	})
	t.Run("eligibility", func(t *testing.T) {
		for _, status := range []domain.TaskStatus{domain.TaskStatusPostponed, domain.TaskStatusReturned} {
			task := seed(t, status, domain.OrderStatusFormed)
			if _, err := repo.Claim(ctx, task.ID, uuid.New()); err != nil {
				t.Fatal(err)
			}
		}
		for _, status := range []domain.TaskStatus{domain.TaskStatusDone, domain.TaskStatusRefused, domain.TaskStatusInProgress} {
			task := seed(t, status, domain.OrderStatusFormed)
			if _, err := repo.Claim(ctx, task.ID, uuid.New()); !errors.Is(err, ErrConflict) {
				t.Fatalf("%s: %v", status, err)
			}
		}
		task := seed(t, domain.TaskStatusCreated, domain.OrderStatusNew)
		if _, err := repo.Claim(ctx, task.ID, uuid.New()); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
		task = seed(t, domain.TaskStatusCreated, domain.OrderStatusFormed)
		db.Model(&task).Update("external_id", "import")
		if _, err := repo.Claim(ctx, task.ID, uuid.New()); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	})
	t.Run("imports standalone and final returns cannot be claimed", func(t *testing.T) {
		for _, kind := range []string{"imported order", "standalone", "final return"} {
			task := seed(t, domain.TaskStatusReturned, domain.OrderStatusFormed)
			switch kind {
			case "imported order":
				if err := db.Model(&domain.Order{}).Where("id = ?", task.OrderID).Update("external_id", "import").Error; err != nil {
					t.Fatal(err)
				}
			case "standalone":
				if err := db.Model(&task).Update("order_id", nil).Error; err != nil {
					t.Fatal(err)
				}
			case "final return":
				item := domain.OrderReturn{OrderID: *task.OrderID, TaskID: &task.ID, TargetType: domain.ReturnTargetTask, Final: true}
				if err := db.Omit(clause.Associations).Create(&item).Error; err != nil {
					t.Fatal(err)
				}
			}
			if _, err := repo.Claim(ctx, task.ID, uuid.New()); !errors.Is(err, ErrConflict) {
				t.Fatalf("%s: %v", kind, err)
			}
		}
	})
	t.Run("pool visibility and count exclude imports and other engineers", func(t *testing.T) {
		engineerID, otherID := uuid.New(), uuid.New()
		own := seed(t, domain.TaskStatusDone, domain.OrderStatusNew)
		db.Model(&own).Update("engineer_id", engineerID)
		free := seed(t, domain.TaskStatusDone, domain.OrderStatusFormed)
		other := seed(t, domain.TaskStatusCreated, domain.OrderStatusFormed)
		db.Model(&other).Update("engineer_id", otherID)
		imported := seed(t, domain.TaskStatusCreated, domain.OrderStatusFormed)
		db.Model(&imported).Update("external_id", "imported")
		for _, tc := range []struct {
			task  domain.Task
			count int64
		}{{own, 1}, {free, 1}, {other, 0}, {imported, 0}} {
			items, total, err := repo.List(ctx, TaskFilter{VisibleToEngineer: &engineerID, OrderID: tc.task.OrderID})
			if err != nil || total != tc.count || int64(len(items)) != tc.count {
				t.Fatalf("list total=%d len=%d error=%v", total, len(items), err)
			}
		}
	})
	t.Run("history failure rolls back assignment", func(t *testing.T) {
		task := seed(t, domain.TaskStatusCreated, domain.OrderStatusFormed)
		if err := db.Exec("ALTER TABLE order_status_histories ADD CONSTRAINT reject_claim CHECK (event_type <> 'task_claimed') NOT VALID").Error; err != nil {
			t.Fatal(err)
		}
		defer db.Exec("ALTER TABLE order_status_histories DROP CONSTRAINT reject_claim")
		if _, err := repo.Claim(ctx, task.ID, uuid.New()); err == nil {
			t.Fatal("expected history failure")
		}
		got, err := repo.FindByID(ctx, task.ID)
		if err != nil || got.EngineerID != nil || got.Status != domain.TaskStatusCreated {
			t.Fatalf("rollback=%+v err=%v", got, err)
		}
		var count int64
		db.Model(&domain.TaskStatusHistory{}).Where("task_id = ?", task.ID).Count(&count)
		if count != 0 {
			t.Fatal("task history not rolled back")
		}
	})
}

const clauseAssociations = clause.Associations

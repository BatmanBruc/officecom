package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

type fakeTaskRepo struct {
	repository.TaskRepository

	tasks  map[uuid.UUID]*domain.Task
	orders *fakeOrderRepo
	events []domain.TaskStatusHistory
}

type fakeReturnRepo struct {
	repository.ReturnRepository

	items []*domain.OrderReturn
}

func newFakeReturnRepo() *fakeReturnRepo {
	return &fakeReturnRepo{}
}

func (r *fakeReturnRepo) Create(_ context.Context, item *domain.OrderReturn) error {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	clone := *item
	r.items = append(r.items, &clone)
	return nil
}

func (r *fakeReturnRepo) Update(_ context.Context, item *domain.OrderReturn) error {
	for index, existing := range r.items {
		if existing.ID == item.ID {
			clone := *item
			r.items[index] = &clone
			return nil
		}
	}
	return repository.ErrNotFound
}

func (r *fakeReturnRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.OrderReturn, error) {
	for _, item := range r.items {
		if item.ID == id {
			clone := *item
			return &clone, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeReturnRepo) FindLatestByTask(_ context.Context, taskID uuid.UUID) (*domain.OrderReturn, error) {
	for index := len(r.items) - 1; index >= 0; index-- {
		if r.items[index].TaskID != nil && *r.items[index].TaskID == taskID {
			clone := *r.items[index]
			return &clone, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeReturnRepo) FindByOrderProduct(
	_ context.Context,
	orderProductID uuid.UUID,
) (*domain.OrderReturn, error) {
	for _, item := range r.items {
		if item.OrderProductID != nil && *item.OrderProductID == orderProductID {
			clone := *item
			return &clone, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeReturnRepo) ListByOrder(_ context.Context, orderID uuid.UUID) ([]domain.OrderReturn, error) {
	var result []domain.OrderReturn
	for _, item := range r.items {
		if item.OrderID == orderID {
			result = append(result, *item)
		}
	}
	return result, nil
}

func newFakeTaskRepo(orders *fakeOrderRepo) *fakeTaskRepo {
	return &fakeTaskRepo{
		tasks:  make(map[uuid.UUID]*domain.Task),
		orders: orders,
	}
}

func (r *fakeTaskRepo) Create(_ context.Context, task *domain.Task) error {
	r.tasks[task.ID] = cloneTask(task)
	return nil
}

func (r *fakeTaskRepo) Update(_ context.Context, task *domain.Task) error {
	if _, exists := r.tasks[task.ID]; !exists {
		return repository.ErrNotFound
	}
	r.tasks[task.ID] = cloneTask(task)
	if r.orders != nil && task.OrderID != nil {
		if order, exists := r.orders.orders[*task.OrderID]; exists {
			for index := range order.Tasks {
				if order.Tasks[index].ID == task.ID {
					order.Tasks[index] = *cloneTask(task)
					break
				}
			}
		}
	}
	return nil
}

func (r *fakeTaskRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Task, error) {
	task, exists := r.tasks[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	return cloneTask(task), nil
}

func (r *fakeTaskRepo) AddStatusHistory(_ context.Context, history *domain.TaskStatusHistory) error {
	r.events = append(r.events, *history)
	return nil
}

func (r *fakeTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	task, exists := r.tasks[id]
	if !exists {
		return repository.ErrNotFound
	}
	delete(r.tasks, id)
	if r.orders != nil && task.OrderID != nil {
		if order, ok := r.orders.orders[*task.OrderID]; ok {
			kept := make([]domain.Task, 0, len(order.Tasks))
			for _, item := range order.Tasks {
				if item.ID != id {
					kept = append(kept, item)
				}
			}
			order.Tasks = kept
		}
	}
	return nil
}

func cloneTask(task *domain.Task) *domain.Task {
	clone := *task
	clone.Equipment = append([]domain.TaskEquipment(nil), task.Equipment...)
	clone.Services = append([]domain.TaskServiceItem(nil), task.Services...)
	clone.Products = append([]domain.TaskProductItem(nil), task.Products...)
	return &clone
}

type taskStatusEnv struct {
	svc      *service.TaskManagement
	orders   *fakeOrderRepo
	tasks    *fakeTaskRepo
	returns  *fakeReturnRepo
	users    *fakeUserRepo
	order    *domain.Order
	task     *domain.Task
	manager  domain.User
	engineer domain.User
}

func newTaskStatusEnv(t *testing.T, orderStatus domain.OrderStatus) *taskStatusEnv {
	t.Helper()

	orders := newFakeOrderRepo()
	tasks := newFakeTaskRepo(orders)
	users := newFakeUserRepo()

	env := &taskStatusEnv{
		orders:  orders,
		tasks:   tasks,
		returns: newFakeReturnRepo(),
		users:   users,
		manager: domain.User{
			ID:        uuid.New(),
			Role:      domain.RoleManager,
			LastName:  "Менеджер",
			FirstName: "Тест",
			Email:     "manager-task@example.com",
			IsActive:  true,
		},
		engineer: domain.User{
			ID:        uuid.New(),
			Role:      domain.RoleEngineer,
			LastName:  "Инженер",
			FirstName: "Тест",
			Email:     "engineer-task@example.com",
			IsActive:  true,
		},
	}
	if err := users.Create(context.Background(), &env.manager); err != nil {
		t.Fatalf("seed manager: %v", err)
	}
	if err := users.Create(context.Background(), &env.engineer); err != nil {
		t.Fatalf("seed engineer: %v", err)
	}

	order := &domain.Order{
		ID:              uuid.New(),
		PublicToken:     "test-token",
		Status:          orderStatus,
		FulfillmentType: domain.FulfillmentPickup,
		PaymentMethod:   domain.PaymentMethodCash,
		PaymentStatus:   domain.PaymentStatusUnpaid,
		Currency:        "RUB",
		ContactName:     "Иван",
		ContactPhone:    "+7 999 000-00-00",
	}
	task := &domain.Task{
		ID:           uuid.New(),
		OrderID:      &order.ID,
		TaskTypeName: "Работа с картриджем",
		Status:       domain.TaskStatusCreated,
		Services: []domain.TaskServiceItem{
			{ServiceName: "Заправка картриджа", Quantity: 1, UnitPrice: 500, TotalPrice: 500},
		},
	}
	order.Tasks = []domain.Task{*task}

	orders.orders[order.ID] = cloneOrder(order)
	tasks.tasks[task.ID] = cloneTask(task)

	env.order = order
	env.task = task
	env.svc = service.NewTaskService(tasks, orders, nil, nil, users, nil, nil).
		WithReturns(env.returns)
	return env
}

func TestTaskWorkflowUpdatesOrderStatus(t *testing.T) {
	ctx := context.Background()
	env := newTaskStatusEnv(t, domain.OrderStatusFormed)

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusInProgress),
	}); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("in_progress without engineer error = %v, want ErrValidation", err)
	}

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:    env.manager.ID,
		ActorRole:  domain.RoleManager,
		TaskID:     env.task.ID,
		EngineerID: &env.engineer.ID,
	}); err != nil {
		t.Fatalf("assign engineer: %v", err)
	}

	started, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusInProgress),
	})
	if err != nil {
		t.Fatalf("in_progress: %v", err)
	}
	if started.WorkStartedAt == nil {
		t.Fatal("work timer must start when task moves to in_progress")
	}

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusDone),
	}); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("done without work error = %v, want ErrValidation", err)
	}

	done, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusDone),
		WorkDone:  workPtr("Картридж заправлен"),
	})
	if err != nil {
		t.Fatalf("done: %v", err)
	}
	if done.Status != domain.TaskStatusDone {
		t.Fatalf("task status = %q, want done", done.Status)
	}
	assertOrderStatus(t, env, domain.OrderStatusReady)

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:      env.manager.ID,
		ActorRole:    domain.RoleManager,
		TaskID:       env.task.ID,
		Status:       statusPtr(domain.TaskStatusReturned),
		ReturnReason: workPtr("Возврат согласован"),
	}); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("return before payment error = %v, want ErrConflict", err)
	}

	env.orders.orders[env.order.ID].Status = domain.OrderStatusCompleted
	env.orders.orders[env.order.ID].PaymentStatus = domain.PaymentStatusPaid

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusReturned),
	}); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("returned without reason error = %v, want ErrValidation", err)
	}

	returned, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:      env.manager.ID,
		ActorRole:    domain.RoleManager,
		TaskID:       env.task.ID,
		Status:       statusPtr(domain.TaskStatusReturned),
		ReturnReason: workPtr("Возврат согласован"),
		RefundAmount: floatPtr(150.5),
		RefundFinal:  boolPtr(false),
	})
	if err != nil {
		t.Fatalf("returned: %v", err)
	}
	if returned.Status != domain.TaskStatusReturned {
		t.Fatalf("task status = %q, want returned", returned.Status)
	}
	if len(env.returns.items) != 1 || env.returns.items[0].Final {
		t.Fatalf("return record = %+v, want one non-final", env.returns.items)
	}
	assertOrderStatus(t, env, domain.OrderStatusCompleted)

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusInProgress),
	}); err != nil {
		t.Fatalf("returned to work: %v", err)
	}
	assertOrderStatus(t, env, domain.OrderStatusCompleted)
	env.tasks.tasks[env.task.ID].Returns = []domain.OrderReturn{*env.returns.items[0]}

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusDone),
		WorkDone:  workPtr("Картридж заправлен повторно"),
	}); err != nil {
		t.Fatalf("done again: %v", err)
	}
	assertOrderStatus(t, env, domain.OrderStatusCompleted)

	final, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:      env.manager.ID,
		ActorRole:    domain.RoleManager,
		TaskID:       env.task.ID,
		Status:       statusPtr(domain.TaskStatusReturned),
		ReturnReason: workPtr("Окончательный возврат"),
		RefundAmount: floatPtr(500),
		RefundFinal:  boolPtr(true),
	})
	if err != nil {
		t.Fatalf("final return: %v", err)
	}
	if final.Status != domain.TaskStatusRefused {
		t.Fatalf("task status = %q, want refused", final.Status)
	}
	if len(env.returns.items) != 1 {
		t.Fatalf("returns = %d, want 1", len(env.returns.items))
	}
	if env.returns.items[0].Amount != 500 || !env.returns.items[0].Final {
		t.Fatalf(
			"refund = %v / %v, want 500 / true",
			env.returns.items[0].Amount, env.returns.items[0].Final,
		)
	}
	assertOrderStatus(t, env, domain.OrderStatusCompleted)
}

func TestTaskWorkCannotStartBeforeOrderFormed(t *testing.T) {
	ctx := context.Background()
	env := newTaskStatusEnv(t, domain.OrderStatusNew)
	env.task.EngineerID = &env.engineer.ID
	env.tasks.tasks[env.task.ID] = cloneTask(env.task)

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		TaskID:    env.task.ID,
		Status:    statusPtr(domain.TaskStatusInProgress),
	}); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("in_progress before order formed error = %v, want ErrConflict", err)
	}
}

func TestEngineerCannotRefuseOrReturnTask(t *testing.T) {
	ctx := context.Background()
	env := newTaskStatusEnv(t, domain.OrderStatusFormed)
	env.task.EngineerID = &env.engineer.ID
	env.task.Status = domain.TaskStatusDone
	env.task.WorkDone = "Работа выполнена"
	env.tasks.tasks[env.task.ID] = cloneTask(env.task)

	if _, err := env.svc.Update(ctx, service.UpdateTaskInput{
		ActorID:      env.engineer.ID,
		ActorRole:    domain.RoleEngineer,
		TaskID:       env.task.ID,
		Status:       statusPtr(domain.TaskStatusReturned),
		ReturnReason: workPtr("Клиент отказался"),
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("engineer return error = %v, want ErrForbidden", err)
	}
}

func TestDeleteTask(t *testing.T) {
	ctx := context.Background()
	env := newTaskStatusEnv(t, domain.OrderStatusFormed)

	if err := env.svc.Delete(ctx, env.engineer.ID, domain.RoleEngineer, env.task.ID); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("engineer delete error = %v, want ErrForbidden", err)
	}

	imported := &domain.Task{
		ID:           uuid.New(),
		TaskTypeName: "Импортированный заказ",
		Status:       domain.TaskStatusCreated,
	}
	env.tasks.tasks[imported.ID] = imported
	if err := env.svc.Delete(ctx, env.manager.ID, domain.RoleManager, imported.ID); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("imported task delete error = %v, want ErrConflict", err)
	}

	env.orders.orders[env.order.ID].Status = domain.OrderStatusCompleted
	if err := env.svc.Delete(ctx, env.manager.ID, domain.RoleManager, env.task.ID); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("completed order task delete error = %v, want ErrConflict", err)
	}

	env.orders.orders[env.order.ID].Status = domain.OrderStatusFormed
	if err := env.svc.Delete(ctx, env.manager.ID, domain.RoleManager, env.task.ID); err != nil {
		t.Fatalf("manager delete: %v", err)
	}
	if _, exists := env.tasks.tasks[env.task.ID]; exists {
		t.Fatal("task must be deleted")
	}
}

func assertOrderStatus(t *testing.T, env *taskStatusEnv, want domain.OrderStatus) {
	t.Helper()
	order, err := env.orders.FindByID(context.Background(), env.order.ID)
	if err != nil {
		t.Fatalf("find order: %v", err)
	}
	if order.Status != want {
		t.Fatalf("order status = %q, want %q", order.Status, want)
	}
}

func statusPtr(status domain.TaskStatus) *domain.TaskStatus {
	return &status
}

func workPtr(value string) *string {
	return &value
}

func floatPtr(value float64) *float64 {
	return &value
}

func boolPtr(value bool) *bool {
	return &value
}

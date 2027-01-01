package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

type fakeOrderRepo struct {
	orders map[uuid.UUID]*domain.Order
}

func newFakeOrderRepo() *fakeOrderRepo {
	return &fakeOrderRepo{orders: make(map[uuid.UUID]*domain.Order)}
}

func (r *fakeOrderRepo) Create(_ context.Context, order *domain.Order) error {
	for index := range order.Equipment {
		if order.Equipment[index].ID == uuid.Nil {
			order.Equipment[index].ID = uuid.New()
		}
		order.Equipment[index].OrderID = order.ID
	}
	order.TotalPrice = orderTotal(order)
	r.orders[order.ID] = cloneOrder(order)
	return nil
}

func (r *fakeOrderRepo) Update(_ context.Context, order *domain.Order) error {
	r.orders[order.ID] = cloneOrder(order)
	return nil
}

func (r *fakeOrderRepo) UpdateEquipment(_ context.Context, order *domain.Order) error {
	r.orders[order.ID] = cloneOrder(order)
	return nil
}

func (r *fakeOrderRepo) AddEquipment(_ context.Context, equipment *domain.OrderEquipment) error {
	order, exists := r.orders[equipment.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	for _, existing := range order.Equipment {
		if existing.Barcode == equipment.Barcode {
			return nil
		}
	}
	if equipment.ID == uuid.Nil {
		equipment.ID = uuid.New()
	}
	order.Equipment = append(order.Equipment, *equipment)
	r.orders[order.ID] = order
	return nil
}

func (r *fakeOrderRepo) AddProduct(_ context.Context, product *domain.OrderProduct) error {
	order, exists := r.orders[product.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	if product.ID == uuid.Nil {
		product.ID = uuid.New()
	}
	order.Products = append(order.Products, *product)
	r.orders[order.ID] = order
	return nil
}

func (r *fakeOrderRepo) UpdateProduct(_ context.Context, product *domain.OrderProduct) error {
	order, exists := r.orders[product.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	for index := range order.Products {
		if order.Products[index].ID == product.ID {
			order.Products[index] = *product
			r.orders[order.ID] = order
			return nil
		}
	}
	return repository.ErrNotFound
}

func (r *fakeOrderRepo) AddPaymentOperation(_ context.Context, operation *domain.OrderPaymentOperation) error {
	order, exists := r.orders[operation.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	if operation.ID == uuid.Nil {
		operation.ID = uuid.New()
	}
	if operation.Kind == domain.PaymentOperationPayment {
		order.PaidAmount += operation.Amount
	}
	order.Payments = append(order.Payments, *operation)
	if order.PaidAmount-order.RefundedAmount >= order.TotalPrice && order.PaidAmount > 0 {
		order.PaymentStatus = domain.PaymentStatusPaid
	} else if order.PaidAmount > 0 {
		order.PaymentStatus = domain.PaymentStatusPartiallyPaid
	}
	r.orders[order.ID] = order
	return nil
}

func (r *fakeOrderRepo) AddExtraCharge(_ context.Context, extra *domain.OrderExtraCharge) error {
	order, exists := r.orders[extra.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	if extra.ID == uuid.Nil {
		extra.ID = uuid.New()
	}
	order.ExtraCharges = append(order.ExtraCharges, *extra)
	order.TotalPrice = orderTotal(order)
	if order.PaidAmount > 0 && order.PaidAmount-order.RefundedAmount < order.TotalPrice {
		order.PaymentStatus = domain.PaymentStatusPartiallyPaid
	}
	r.orders[order.ID] = order
	return nil
}

func (r *fakeOrderRepo) DeleteExtraCharge(_ context.Context, orderID, extraID uuid.UUID) error {
	order, exists := r.orders[orderID]
	if !exists {
		return repository.ErrNotFound
	}
	extras := make([]domain.OrderExtraCharge, 0, len(order.ExtraCharges))
	found := false
	for _, extra := range order.ExtraCharges {
		if extra.ID == extraID {
			found = true
			continue
		}
		extras = append(extras, extra)
	}
	if !found {
		return repository.ErrNotFound
	}
	order.ExtraCharges = extras
	order.TotalPrice = orderTotal(order)
	r.orders[order.ID] = order
	return nil
}

func (r *fakeOrderRepo) FindProduct(_ context.Context, orderID, productID uuid.UUID) (*domain.OrderProduct, error) {
	order, exists := r.orders[orderID]
	if !exists {
		return nil, repository.ErrNotFound
	}
	for index := range order.Products {
		if order.Products[index].ID == productID {
			item := order.Products[index]
			return &item, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeOrderRepo) DeleteProduct(_ context.Context, product *domain.OrderProduct) error {
	order, exists := r.orders[product.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	products := make([]domain.OrderProduct, 0, len(order.Products))
	for _, item := range order.Products {
		if item.ID != product.ID {
			products = append(products, item)
		}
	}
	order.Products = products
	r.orders[order.ID] = order
	return nil
}

func (r *fakeOrderRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, exists := r.orders[id]; !exists {
		return repository.ErrNotFound
	}
	delete(r.orders, id)
	return nil
}

func (r *fakeOrderRepo) RecalculateTotal(_ context.Context, orderID uuid.UUID) error {
	order, exists := r.orders[orderID]
	if !exists {
		return repository.ErrNotFound
	}
	order.TotalPrice = orderTotal(order)
	r.orders[order.ID] = order
	return nil
}

func orderTotal(order *domain.Order) float64 {
	var total float64
	for _, product := range order.Products {
		total += product.TotalPrice
	}
	for _, task := range order.Tasks {
		for _, service := range task.Services {
			total += service.TotalPrice
		}
		for _, product := range task.Products {
			total += product.TotalPrice
		}
	}
	for _, extra := range order.ExtraCharges {
		total += extra.Amount
	}
	return total
}

func (r *fakeOrderRepo) UpdateWithHistory(
	_ context.Context,
	order *domain.Order,
	history *domain.OrderStatusHistory,
) error {
	stored, exists := r.orders[order.ID]
	if !exists {
		return repository.ErrNotFound
	}
	updated := cloneOrder(order)
	updated.StatusHistory = append(updated.StatusHistory, *history)
	r.orders[stored.ID] = updated
	return nil
}

func (r *fakeOrderRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	order, exists := r.orders[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	return cloneOrder(order), nil
}

func (r *fakeOrderRepo) FindByPublicToken(_ context.Context, token string) (*domain.Order, error) {
	for _, order := range r.orders {
		if order.PublicToken == token {
			return cloneOrder(order), nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeOrderRepo) List(_ context.Context, _ repository.OrderFilter) ([]domain.Order, int64, error) {
	orders := make([]domain.Order, 0, len(r.orders))
	for _, order := range r.orders {
		orders = append(orders, *cloneOrder(order))
	}
	return orders, int64(len(orders)), nil
}

func (r *fakeOrderRepo) AddStatusHistory(_ context.Context, history *domain.OrderStatusHistory) error {
	order, exists := r.orders[history.OrderID]
	if !exists {
		return repository.ErrNotFound
	}
	order.StatusHistory = append(order.StatusHistory, *history)
	return nil
}

func cloneOrder(order *domain.Order) *domain.Order {
	clone := *order
	clone.Equipment = append([]domain.OrderEquipment(nil), order.Equipment...)
	clone.Products = append([]domain.OrderProduct(nil), order.Products...)
	clone.Tasks = append([]domain.Task(nil), order.Tasks...)
	clone.Returns = append([]domain.OrderReturn(nil), order.Returns...)
	clone.Payments = append([]domain.OrderPaymentOperation(nil), order.Payments...)
	clone.ExtraCharges = append([]domain.OrderExtraCharge(nil), order.ExtraCharges...)
	clone.StatusHistory = append([]domain.OrderStatusHistory(nil), order.StatusHistory...)
	return &clone
}

type fakeUserRepo struct {
	users map[uuid.UUID]*domain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[uuid.UUID]*domain.User)}
}

func (r *fakeUserRepo) Create(_ context.Context, user *domain.User) error {
	for _, existing := range r.users {
		if existing.Email == user.Email {
			return repository.ErrConflict
		}
	}
	r.users[user.ID] = user
	return nil
}

func (r *fakeUserRepo) Update(_ context.Context, user *domain.User) error {
	r.users[user.ID] = user
	return nil
}

func (r *fakeUserRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	user, exists := r.users[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	clone := *user
	return &clone, nil
}

func (r *fakeUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, user := range r.users {
		if user.Email == email {
			clone := *user
			return &clone, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeUserRepo) List(_ context.Context, filter repository.UserFilter) ([]domain.User, int64, error) {
	matched := make([]domain.User, 0, len(r.users))
	search := strings.ToLower(strings.TrimSpace(filter.Search))

	for _, user := range r.users {
		if filter.Role != nil && user.Role != *filter.Role {
			continue
		}
		if filter.IsActive != nil && user.IsActive != *filter.IsActive {
			continue
		}
		if search != "" {
			haystack := strings.ToLower(user.DisplayName() + " " + user.Email + " " + user.Phone)
			if !strings.Contains(haystack, search) {
				continue
			}
		}
		if filter.TaskTypeID != nil {
			found := false
			for _, competency := range user.Competencies {
				if competency.ID == *filter.TaskTypeID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		matched = append(matched, *user)
	}

	total := int64(len(matched))
	offset := filter.Page.Offset
	limit := filter.Page.Limit
	if limit <= 0 {
		limit = 20
	}
	if offset >= len(matched) {
		return []domain.User{}, total, nil
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[offset:end], total, nil
}

type fakeServiceRepo struct {
	services map[uuid.UUID]*domain.Service
}

func newFakeServiceRepo() *fakeServiceRepo {
	return &fakeServiceRepo{services: make(map[uuid.UUID]*domain.Service)}
}

func (r *fakeServiceRepo) Create(_ context.Context, item *domain.Service) error {
	for _, existing := range r.services {
		if existing.Slug == item.Slug {
			return repository.ErrConflict
		}
	}
	r.services[item.ID] = item
	return nil
}

func (r *fakeServiceRepo) Update(_ context.Context, item *domain.Service) error {
	for _, existing := range r.services {
		if existing.ID != item.ID && existing.Slug == item.Slug {
			return repository.ErrConflict
		}
	}
	r.services[item.ID] = item
	return nil
}

func (r *fakeServiceRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Service, error) {
	item, exists := r.services[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	clone := *item
	clone.Options = append([]domain.ServiceOption(nil), item.Options...)
	return &clone, nil
}

func (r *fakeServiceRepo) FindBySlug(_ context.Context, slug string) (*domain.Service, error) {
	for _, item := range r.services {
		if item.Slug == slug {
			clone := *item
			return &clone, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeServiceRepo) List(_ context.Context, filter repository.ServiceFilter) ([]domain.Service, int64, error) {
	matched := make([]domain.Service, 0, len(r.services))
	search := strings.ToLower(strings.TrimSpace(filter.Search))

	for _, item := range r.services {
		if filter.IsActive != nil && item.IsActive != *filter.IsActive {
			continue
		}
		if filter.IsActive == nil && filter.ActiveOnly && !item.IsActive {
			continue
		}
		if search != "" {
			haystack := strings.ToLower(item.Name + " " + item.Description)
			if !strings.Contains(haystack, search) {
				continue
			}
		}
		matched = append(matched, *item)
	}

	total := int64(len(matched))
	offset := filter.Page.Offset
	limit := filter.Page.Limit
	if limit <= 0 {
		limit = 20
	}
	if offset >= len(matched) {
		return []domain.Service{}, total, nil
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[offset:end], total, nil
}

type fakeCompetencyRepo struct {
	taskTypes map[uuid.UUID]map[uuid.UUID]struct{}
}

func newFakeCompetencyRepo() *fakeCompetencyRepo {
	return &fakeCompetencyRepo{taskTypes: make(map[uuid.UUID]map[uuid.UUID]struct{})}
}

func (r *fakeCompetencyRepo) Replace(_ context.Context, userID uuid.UUID, taskTypeIDs []uuid.UUID) error {
	next := make(map[uuid.UUID]struct{}, len(taskTypeIDs))
	for _, taskTypeID := range taskTypeIDs {
		next[taskTypeID] = struct{}{}
	}
	r.taskTypes[userID] = next
	return nil
}

func (r *fakeCompetencyRepo) ListTaskTypeIDs(_ context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	allowed := r.taskTypes[userID]
	result := make([]uuid.UUID, 0, len(allowed))
	for taskTypeID := range allowed {
		result = append(result, taskTypeID)
	}
	return result, nil
}

type testEnv struct {
	svc          *service.OrderService
	orders       *fakeOrderRepo
	users        *fakeUserRepo
	services     *fakeServiceRepo
	competencies *fakeCompetencyRepo
	returns      *fakeReturnRepo

	client   domain.User
	manager  domain.User
	engineer domain.User
	admin    domain.User

	serviceA domain.Service
	serviceB domain.Service
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	env := &testEnv{
		orders:       newFakeOrderRepo(),
		users:        newFakeUserRepo(),
		services:     newFakeServiceRepo(),
		competencies: newFakeCompetencyRepo(),
		returns:      newFakeReturnRepo(),
		client: domain.User{
			ID:       uuid.New(),
			Role:     domain.RoleClient,
			LastName: "Клиент", FirstName: "Иван", MiddleName: "Петрович",
			Email:    "client@example.com",
			Phone:    "+7 999 111-11-11",
			IsActive: true,
		},
		manager: domain.User{
			ID:       uuid.New(),
			Role:     domain.RoleManager,
			LastName: "Менеджер Ольга", FirstName: "Менеджер Ольга",
			Email:    "manager@example.com",
			IsActive: true,
		},
		engineer: domain.User{
			ID:       uuid.New(),
			Role:     domain.RoleEngineer,
			LastName: "Инженер Павел", FirstName: "Инженер Павел",
			Email:    "engineer@example.com",
			IsActive: true,
		},
		admin: domain.User{
			ID:       uuid.New(),
			Role:     domain.RoleAdmin,
			LastName: "Администратор", FirstName: "Администратор",
			Email:    "admin@example.com",
			IsActive: true,
		},
	}

	for _, user := range []domain.User{env.client, env.manager, env.engineer, env.admin} {
		if err := env.users.Create(context.Background(), &user); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}

	env.serviceA = domain.Service{
		ID:        uuid.New(),
		Slug:      "cartridge-refill",
		Name:      "Заправка картриджа",
		BasePrice: 100000,
		Currency:  "RUB",
		IsActive:  true,
		Options: domain.ServiceOptions{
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
		},
	}
	env.serviceB = domain.Service{
		ID:        uuid.New(),
		Slug:      "printer-setup",
		Name:      "Настройка принтера",
		BasePrice: 200000,
		Currency:  "RUB",
		IsActive:  true,
	}

	if err := env.services.Create(context.Background(), &env.serviceA); err != nil {
		t.Fatalf("seed service A: %v", err)
	}
	if err := env.services.Create(context.Background(), &env.serviceB); err != nil {
		t.Fatalf("seed service B: %v", err)
	}
	if err := env.competencies.Replace(context.Background(), env.engineer.ID, []uuid.UUID{
		env.serviceA.ID,
		env.serviceB.ID,
	}); err != nil {
		t.Fatalf("seed competencies: %v", err)
	}

	env.svc = service.NewOrderService(env.orders, env.users, env.competencies).
		WithReturns(env.returns)
	return env
}

func (e *testEnv) managerDraftInput() service.CreateOrderInput {
	return service.CreateOrderInput{
		ActorID:         e.manager.ID,
		ActorRole:       domain.RoleManager,
		Draft:           true,
		ClientID:        &e.client.ID,
		ContactName:     "Иван",
		ContactPhone:    "+7 999 000-00-00",
		FulfillmentType: domain.FulfillmentPickup,
		PaymentMethod:   domain.PaymentMethodCash,
	}
}

func (e *testEnv) createOrder(t *testing.T) *domain.Order {
	t.Helper()
	order := &domain.Order{
		ID:              uuid.New(),
		ClientID:        &e.client.ID,
		FulfillmentType: domain.FulfillmentPickup,
		ContactName:     "Клиент Иван Петрович",
		ContactPhone:    "+7 999 111-11-11",
		Status:          domain.OrderStatusFormed,
		PaymentMethod:   domain.PaymentMethodCash,
		PaymentStatus:   domain.PaymentStatusUnpaid,
		Currency:        "RUB",
		PublicToken:     uuid.NewString(),
		StatusHistory: []domain.OrderStatusHistory{{
			Status:  domain.OrderStatusFormed,
			Comment: "Заказ создан и оформлен",
		}},
	}
	if err := e.orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	created, err := e.orders.FindByID(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("read seeded order: %v", err)
	}
	return created
}

func (e *testEnv) prepareReadyOrder(t *testing.T) *domain.Order {
	t.Helper()
	order := e.createOrder(t)
	if _, err := e.svc.AddExtraCharge(
		context.Background(),
		e.manager.ID,
		domain.RoleManager,
		order.ID,
		100000,
		"Тестовая сумма",
	); err != nil {
		t.Fatalf("add extra charge: %v", err)
	}
	ready, err := e.svc.SetStatus(
		context.Background(),
		e.manager.ID,
		domain.RoleManager,
		order.ID,
		domain.OrderStatusReady,
		"",
	)
	if err != nil {
		t.Fatalf("ready order: %v", err)
	}
	if ready.Status != domain.OrderStatusReady {
		t.Fatalf("status = %q, want ready", ready.Status)
	}
	return ready
}



func TestCreateOrderFillsContactFromClientProfile(t *testing.T) {
	env := newTestEnv(t)
	input := env.managerDraftInput()
	input.ContactName = ""
	input.ContactPhone = ""

	order, err := env.svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.ContactName != "Клиент Иван Петрович" {
		t.Fatalf("contact name = %q", order.ContactName)
	}
	if order.ContactPhone != "+7 999 111-11-11" {
		t.Fatalf("contact phone = %q", order.ContactPhone)
	}
}

func TestCreateOrderKeepsExplicitContact(t *testing.T) {
	env := newTestEnv(t)
	input := env.managerDraftInput()

	order, err := env.svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.ContactName != "Иван" || order.ContactPhone != "+7 999 000-00-00" {
		t.Fatalf("explicit contact overwritten: %q / %q", order.ContactName, order.ContactPhone)
	}
}



func TestCreateManagerDraft(t *testing.T) {
	env := newTestEnv(t)
	input := env.managerDraftInput()

	order, err := env.svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if order.Status != domain.OrderStatusNew {
		t.Fatalf("status = %q, want new", order.Status)
	}
	if order.ClientID == nil || *order.ClientID != env.client.ID {
		t.Fatalf("client = %v, want %s", order.ClientID, env.client.ID)
	}
}

func TestCreateOrderRequiresTaskOrProduct(t *testing.T) {
	env := newTestEnv(t)
	input := env.managerDraftInput()
	input.Draft = false

	if _, err := env.svc.Create(context.Background(), input); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("error = %v, want ErrValidation", err)
	}
}

func TestClientCannotCreateOrder(t *testing.T) {
	env := newTestEnv(t)
	input := env.managerDraftInput()
	input.ActorID = env.client.ID
	input.ActorRole = domain.RoleClient

	if _, err := env.svc.Create(context.Background(), input); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}

func TestAssignAndCompleteOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	assigned, err := env.svc.Assign(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
		env.engineer.ID,
	)
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	if assigned.Status != domain.OrderStatusFormed {
		t.Fatalf("status = %q, want formed after assignment", assigned.Status)
	}

	formed, err := env.svc.SetStatus(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
		domain.OrderStatusFormed,
		"",
	)
	if err != nil {
		t.Fatalf("form order: %v", err)
	}
	if formed.Status != domain.OrderStatusFormed {
		t.Fatalf("status = %q, want formed", formed.Status)
	}

	ready, err := env.svc.SetStatus(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
		domain.OrderStatusReady,
		"",
	)
	if err != nil {
		t.Fatalf("complete order: %v", err)
	}
	if ready.Status != domain.OrderStatusReady {
		t.Fatalf("status = %q, want ready", ready.Status)
	}

	completed, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	)
	if err != nil {
		t.Fatalf("confirm payment: %v", err)
	}
	if completed.Status != domain.OrderStatusCompleted {
		t.Fatalf("status = %q, want completed", completed.Status)
	}
}


func TestConfirmPaymentRequiresReadyOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)
	if _, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("payment before ready error = %v, want ErrConflict", err)
	}
}

func TestConfirmPaymentIsIdempotent(t *testing.T) {
	env := newTestEnv(t)
	order := env.prepareReadyOrder(t)

	paid, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	)
	if err != nil {
		t.Fatalf("confirm payment: %v", err)
	}
	if paid.PaymentStatus != domain.PaymentStatusPaid || paid.PaidAt == nil {
		t.Fatalf("payment = %q, paid_at = %v", paid.PaymentStatus, paid.PaidAt)
	}
	if paid.Status != domain.OrderStatusCompleted {
		t.Fatalf("status = %q, want completed", paid.Status)
	}

	again, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	)
	if err != nil {
		t.Fatalf("confirm payment again: %v", err)
	}
	if again.PaymentStatus != domain.PaymentStatusPaid {
		t.Fatalf("payment = %q, want paid", again.PaymentStatus)
	}
}

func TestConfirmPaymentCompletesSettledPartialRefund(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)
	stored := env.orders.orders[order.ID]
	stored.Status = domain.OrderStatusReady
	stored.TotalPrice = 1000
	stored.PaidAmount = 1500
	stored.RefundedAmount = 500
	stored.PaymentStatus = domain.PaymentStatusPartialRefunded

	completed, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	)
	if err != nil {
		t.Fatalf("confirm payment: %v", err)
	}
	if completed.Status != domain.OrderStatusCompleted {
		t.Fatalf("status = %q, want completed", completed.Status)
	}
	if completed.PaymentStatus != domain.PaymentStatusPartialRefunded {
		t.Fatalf("payment status = %q, want partial_refunded", completed.PaymentStatus)
	}
	if completed.PaidAt == nil {
		t.Fatal("paid_at must be set")
	}
}

func TestConfirmPaymentRejectsPartialRefundWithDebt(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)
	stored := env.orders.orders[order.ID]
	stored.Status = domain.OrderStatusReady
	stored.TotalPrice = 1000
	stored.PaidAmount = 1000
	stored.RefundedAmount = 100
	stored.PaymentStatus = domain.PaymentStatusPartialRefunded

	if _, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
}

func TestConfirmPaymentRejectsFullyRefundedOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)
	stored := env.orders.orders[order.ID]
	stored.Status = domain.OrderStatusReady
	stored.TotalPrice = 1000
	stored.PaidAmount = 1000
	stored.RefundedAmount = 1000
	stored.PaymentStatus = domain.PaymentStatusRefunded

	if _, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
}

func TestCreateProductReturnRejectsToner(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)
	typeID := uint64(77)
	productID := uuid.New()
	orderProductID := uuid.New()
	stored := env.orders.orders[order.ID]
	stored.Status = domain.OrderStatusCompleted
	stored.PaymentStatus = domain.PaymentStatusPaid
	stored.PaidAmount = 1000
	stored.TotalPrice = 1000
	stored.Products = []domain.OrderProduct{{
		ID:            orderProductID,
		OrderID:       order.ID,
		ProductID:     &productID,
		Product: &domain.Product{
			ID:            productID,
			Name:          "Тонер",
			ProductTypeID: &typeID,
			ProductType:   &domain.EquipmentType{ID: typeID, Code: "toner"},
		},
		ProductName: "Тонер",
		Quantity:    1,
		Unit:        "шт",
		UnitPrice:   500,
		TotalPrice:  500,
	}}

	_, err := env.svc.CreateProductReturn(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
		service.CreateProductReturnInput{
			OrderProductID: orderProductID,
			Reason:         "Тестовый возврат тонера",
			Final:          true,
			Amount:         500,
		},
	)
	if !errors.Is(err, service.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
	if len(env.returns.items) != 0 {
		t.Fatalf("return was created: %+v", env.returns.items)
	}
}

func TestGetOrderAccess(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	if _, err := env.svc.Get(context.Background(), env.client.ID, domain.RoleClient, order.ID); err != nil {
		t.Fatalf("owner must see order: %v", err)
	}
	if _, err := env.svc.Get(context.Background(), uuid.New(), domain.RoleClient, order.ID); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("other client error = %v, want ErrForbidden", err)
	}
	if _, err := env.svc.Get(context.Background(), env.manager.ID, domain.RoleManager, order.ID); err != nil {
		t.Fatalf("manager must see order: %v", err)
	}
	if _, err := env.svc.Get(context.Background(), env.engineer.ID, domain.RoleEngineer, order.ID); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("unassigned engineer error = %v, want ErrForbidden", err)
	}

	if _, err := env.svc.Assign(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
		env.engineer.ID,
	); err != nil {
		t.Fatalf("assign engineer: %v", err)
	}
	if _, err := env.svc.Get(context.Background(), env.engineer.ID, domain.RoleEngineer, order.ID); err != nil {
		t.Fatalf("assigned engineer must see order: %v", err)
	}
}

func TestManagerClaimsOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	claimed, err := env.svc.ClaimForProcessing(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if claimed.ManagerID == nil || *claimed.ManagerID != env.manager.ID {
		t.Fatalf("manager = %v, want %s", claimed.ManagerID, env.manager.ID)
	}
	if claimed.Status != domain.OrderStatusFormed {
		t.Fatalf("status = %q, want formed", claimed.Status)
	}
	if len(claimed.StatusHistory) != 2 {
		t.Fatalf("history entries = %d, want 2", len(claimed.StatusHistory))
	}

	again, err := env.svc.ClaimForProcessing(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	)
	if err != nil {
		t.Fatalf("claim again: %v", err)
	}
	if len(again.StatusHistory) != 2 {
		t.Fatalf("idempotent claim added history: %d", len(again.StatusHistory))
	}

	otherManager := domain.User{
		ID:       uuid.New(),
		Role:     domain.RoleManager,
		LastName: "Другой менеджер", FirstName: "Другой менеджер",
		Email:    "other-manager@example.com",
		IsActive: true,
	}
	if err := env.users.Create(context.Background(), &otherManager); err != nil {
		t.Fatalf("seed other manager: %v", err)
	}

	if _, err := env.svc.ClaimForProcessing(
		context.Background(),
		otherManager.ID,
		domain.RoleManager,
		order.ID,
	); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("other manager error = %v, want ErrConflict", err)
	}
}

func TestClientCannotClaimOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	if _, err := env.svc.ClaimForProcessing(
		context.Background(),
		env.client.ID,
		domain.RoleClient,
		order.ID,
	); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}

func TestManagerCanUpdateOrderEngineerCannot(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	contactName := "Новый контакт"
	comment := "Уточнили детали"
	updated, err := env.svc.Update(context.Background(), service.UpdateOrderInput{
		ActorID:     env.manager.ID,
		ActorRole:   domain.RoleManager,
		OrderID:     order.ID,
		ContactName: &contactName,
		Comment:     &comment,
	})
	if err != nil {
		t.Fatalf("manager update: %v", err)
	}
	if updated.ContactName != contactName || updated.Comment != comment {
		t.Fatalf("updated = %+v", updated)
	}

	if _, err := env.svc.Assign(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
		env.engineer.ID,
	); err != nil {
		t.Fatalf("assign: %v", err)
	}

	// Инженер только просматривает заказ, даже если назначен на него.
	engineerComment := "Приступил к работе"
	if _, err := env.svc.Update(context.Background(), service.UpdateOrderInput{
		ActorID:   env.engineer.ID,
		ActorRole: domain.RoleEngineer,
		OrderID:   order.ID,
		Comment:   &engineerComment,
	}); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("engineer comment update error = %v, want ErrForbidden", err)
	}
}

func TestOrderClientCannotBeChanged(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)
	otherClient := domain.User{
		ID:       uuid.New(),
		Role:     domain.RoleClient,
		LastName: "Другой клиент", FirstName: "Другой клиент",
		Email:    "other-client@example.com",
		IsActive: true,
	}
	if err := env.users.Create(context.Background(), &otherClient); err != nil {
		t.Fatalf("seed other client: %v", err)
	}

	if _, err := env.svc.Update(context.Background(), service.UpdateOrderInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		OrderID:   order.ID,
		ClientID:  &otherClient.ID,
	}); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
}

func TestCannotUpdateCompletedOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.prepareReadyOrder(t)
	if _, err := env.svc.ConfirmPayment(
		context.Background(),
		env.manager.ID,
		domain.RoleManager,
		order.ID,
	); err != nil {
		t.Fatalf("confirm payment: %v", err)
	}

	comment := "Поздний комментарий"
	if _, err := env.svc.Update(context.Background(), service.UpdateOrderInput{
		ActorID:   env.manager.ID,
		ActorRole: domain.RoleManager,
		OrderID:   order.ID,
		Comment:   &comment,
	}); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
}

func TestDeleteOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	// Менеджер удалять не может — только администратор.
	if err := env.svc.Delete(
		context.Background(), env.manager.ID, domain.RoleManager, order.ID,
	); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("manager delete error = %v, want ErrForbidden", err)
	}
	if _, err := env.svc.Get(context.Background(), env.manager.ID, domain.RoleManager, order.ID); err != nil {
		t.Fatalf("order must survive forbidden delete: %v", err)
	}

	// Оплаченный заказ удалять нельзя.
	paid := env.prepareReadyOrder(t)
	if _, err := env.svc.ConfirmPayment(
		context.Background(), env.manager.ID, domain.RoleManager, paid.ID,
	); err != nil {
		t.Fatalf("confirm payment: %v", err)
	}
	if err := env.svc.Delete(
		context.Background(), env.manager.ID, domain.RoleAdmin, paid.ID,
	); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("paid delete error = %v, want ErrConflict", err)
	}

	if err := env.svc.Delete(
		context.Background(), env.manager.ID, domain.RoleAdmin, order.ID,
	); err != nil {
		t.Fatalf("admin delete: %v", err)
	}
	if _, err := env.svc.Get(context.Background(), env.manager.ID, domain.RoleManager, order.ID); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("deleted order error = %v, want ErrNotFound", err)
	}
}

func TestGetPublicOrder(t *testing.T) {
	env := newTestEnv(t)
	order := env.createOrder(t)

	public, err := env.svc.GetPublic(context.Background(), order.PublicToken)
	if err != nil {
		t.Fatalf("get public: %v", err)
	}
	if public.ID != order.ID {
		t.Fatalf("id = %s, want %s", public.ID, order.ID)
	}
	if len(public.StatusHistory) != 1 {
		t.Fatalf("history = %d, want 1", len(public.StatusHistory))
	}
	if public.ManagerPhone != nil {
		t.Fatalf("manager phone = %v, want nil", public.ManagerPhone)
	}

	if _, err := env.svc.GetPublic(context.Background(), "unknown-token"); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("unknown token error = %v, want ErrNotFound", err)
	}
}


func TestDueDateValidation(t *testing.T) {
	env := newTestEnv(t)
	input := env.managerDraftInput()
	past := time.Now().UTC().Add(-time.Hour)
	input.DueDate = &past

	if _, err := env.svc.Create(context.Background(), input); !errors.Is(err, service.ErrValidation) {
		t.Fatalf("error = %v, want ErrValidation", err)
	}
}

package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
)

// Page — параметры пагинации.
type Page struct {
	Limit  int
	Offset int
}

// UserFilter — фильтр списка пользователей.
type UserFilter struct {
	Role                *domain.Role
	TaskTypeID          *uuid.UUID
	IsActive            *bool
	ExcludeAdmins       bool
	Search              string
	PreloadCompetencies bool
	Page                Page
}

// ServiceFilter — фильтр списка услуг.
type ServiceFilter struct {
	ActiveOnly bool
	IsActive   *bool
	Search     string
	Page       Page
}

// OrderFilter — фильтр списка заказов.
type OrderFilter struct {
	Status         *domain.OrderStatus
	ClientID       *uuid.UUID
	EngineerID     *uuid.UUID
	TaskEngineerID *uuid.UUID
	ServiceID      *uuid.UUID
	IsAsap         *bool
	Search         string
	DateFrom       *time.Time
	DateTo         *time.Time
	Page           Page
}

// NotificationFilter — фильтр уведомлений пользователя.
type NotificationFilter struct {
	UnreadOnly bool
	OrderID    *uuid.UUID
	Page       Page
}

// ProductFilter — фильтр списка комплектующих.
type ProductFilter struct {
	Search        string
	ProductTypeID *uint64
	Page          Page
}

// ActionFilter — фильтр списка действий.
type ActionFilter struct {
	Search string
	Page   Page
}

// EquipmentFilter — фильтр списка экземпляров оборудования.
type EquipmentFilter struct {
	TypeID *uint64
	Search string
	Page   Page
}

// TaskFilter — фильтр списка задач.
type TaskFilter struct {
	// VisibleToEngineer includes own tasks and the unassigned formed-order pool.
	VisibleToEngineer *uuid.UUID
	OrderID           *uuid.UUID
	EngineerID        *uuid.UUID
	Status            *domain.TaskStatus
	TaskTypeCode      string
	Search            string
	HasEquipment      bool
	EquipmentID       *uint64
	Page              Page
}

// ClientEquipmentFilter — фильтр оборудования клиентов.
type ClientEquipmentFilter struct {
	ClientID    *uuid.UUID
	EquipmentID *uint64
	Search      string
	Page        Page
}

// EquipmentExemplarFilter — фильтр списка экземпляров оборудования.
type EquipmentExemplarFilter struct {
	TypeID *uint64
	Search string
	Limit  int
}

// EquipmentTypeRepository — доступ к типам оборудования и их схеме.
type EquipmentTypeRepository interface {
	CreateType(ctx context.Context, equipmentType *domain.EquipmentType) error
	UpdateType(ctx context.Context, equipmentType *domain.EquipmentType) error
	ListTypes(ctx context.Context) ([]domain.EquipmentType, error)
	FindTypeByID(ctx context.Context, id uint64) (*domain.EquipmentType, error)
	FindTypeByCode(ctx context.Context, code string) (*domain.EquipmentType, error)
	CreateField(ctx context.Context, field *domain.EquipmentTypeField) error
	FindFieldByID(ctx context.Context, id uint64) (*domain.EquipmentTypeField, error)
	UpdateField(ctx context.Context, field *domain.EquipmentTypeField) error
	DeleteField(ctx context.Context, id uint64) error
	SetFieldActive(ctx context.Context, id uint64, active bool) error
	CreateOption(ctx context.Context, option *domain.EquipmentFieldOption) error
	FindOptionByID(ctx context.Context, id uint64) (*domain.EquipmentFieldOption, error)
	ListOptions(ctx context.Context, fieldID uint64, activeOnly bool) ([]domain.EquipmentFieldOption, error)
}

// DictionaryRepository — доступ к справочникам и их значениям.
type DictionaryRepository interface {
	CreateKind(ctx context.Context, kind *domain.DictionaryKind) error
	UpdateKind(ctx context.Context, kind *domain.DictionaryKind) error
	FindKindByID(ctx context.Context, id uint64) (*domain.DictionaryKind, error)
	FindKindBySlug(ctx context.Context, slug string) (*domain.DictionaryKind, error)
	ListKinds(ctx context.Context) ([]domain.DictionaryKind, error)

	CreateItem(ctx context.Context, item *domain.DictionaryItem) error
	UpdateItem(ctx context.Context, item *domain.DictionaryItem) error
	FindItemByID(ctx context.Context, id uint64) (*domain.DictionaryItem, error)
	FindItemByValue(ctx context.Context, kindID uint64, value string) (*domain.DictionaryItem, error)
	ListItems(ctx context.Context, kindID uint64) ([]domain.DictionaryItem, error)
}

// CashRegisterModelRepository — доступ к справочнику моделей ККТ.
type CashRegisterModelRepository interface {
	List(ctx context.Context, search string, limit int) ([]domain.CashRegisterModel, int64, error)
}

// EquipmentRepository — доступ к экземплярам оборудования.
type EquipmentRepository interface {
	Create(ctx context.Context, equipment *domain.Equipment) error
	Update(ctx context.Context, equipment *domain.Equipment) error
	FindByID(ctx context.Context, id uint64) (*domain.Equipment, error)
	FindByBarcode(ctx context.Context, barcode string) (*domain.Equipment, error)
	List(ctx context.Context, filter EquipmentFilter) ([]domain.Equipment, int64, error)
}

// EquipmentExemplarRepository — доступ к экземплярам оборудования.
type EquipmentExemplarRepository interface {
	List(ctx context.Context, filter EquipmentExemplarFilter) ([]domain.EquipmentExemplar, error)
	FindByID(ctx context.Context, id uint64) (*domain.EquipmentExemplar, error)
	Create(ctx context.Context, exemplar *domain.EquipmentExemplar) error
	Update(ctx context.Context, exemplar *domain.EquipmentExemplar) error
	Delete(ctx context.Context, id uint64) error
}

// ClientEquipmentRepository — доступ к оборудованию клиентов.
type ClientEquipmentRepository interface {
	Create(ctx context.Context, item *domain.ClientEquipment) error
	Update(ctx context.Context, item *domain.ClientEquipment) error
	FindByID(ctx context.Context, id uint64) (*domain.ClientEquipment, error)
	FindByBarcode(ctx context.Context, barcode string) (*domain.ClientEquipment, error)
	List(ctx context.Context, filter ClientEquipmentFilter) ([]domain.ClientEquipment, int64, error)
	Delete(ctx context.Context, id uint64) error
}

// TaskRepository — доступ к задачам.
type TaskRepository interface {
	Claim(ctx context.Context, taskID, engineerID uuid.UUID) (*domain.Task, error)
	Create(ctx context.Context, task *domain.Task) error
	Update(ctx context.Context, task *domain.Task) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	List(ctx context.Context, filter TaskFilter) ([]domain.Task, int64, error)
	CountByOrderEquipment(ctx context.Context, orderID uuid.UUID, equipmentID uint64) (int64, error)
	CountByOrderEquipmentExcluding(ctx context.Context, orderID uuid.UUID, equipmentID uint64, excludeTaskID uuid.UUID) (int64, error)
	CountActiveOrdersForEquipment(ctx context.Context, equipmentID uint64, excludeOrderID uuid.UUID) (int64, error)
	AddServiceHistory(ctx context.Context, history *domain.TaskServiceHistory) error
	UpdateServiceItem(ctx context.Context, item *domain.TaskServiceItem) error
	SaveProductItem(ctx context.Context, item *domain.TaskProductItem) error
	DeleteServiceItem(ctx context.Context, taskID uuid.UUID, serviceItemID uint64) error
	DeleteProductItem(ctx context.Context, taskID uuid.UUID, productItemID uint64) error
	ListServiceHistory(ctx context.Context, taskID uuid.UUID) ([]domain.TaskServiceHistory, error)
	AddStatusHistory(ctx context.Context, history *domain.TaskStatusHistory) error
	ListStatusHistory(ctx context.Context, taskID uuid.UUID) ([]domain.TaskStatusHistory, error)
	AssignEngineerByOrder(ctx context.Context, orderID, engineerID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// TaskEventRepository — события работы над задачей.
type TaskEventRepository interface {
	Create(ctx context.Context, event *domain.TaskEvent) error
	ListByTask(ctx context.Context, taskID uuid.UUID) ([]domain.TaskEvent, error)
}

// TaskTypeRepository — доступ к шаблонам задач.
type TaskTypeRepository interface {
	Create(ctx context.Context, taskType *domain.TaskType) error
	Update(ctx context.Context, taskType *domain.TaskType) error
	UpdateMeta(ctx context.Context, taskType *domain.TaskType) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.TaskType, error)
	List(ctx context.Context, activeOnly bool) ([]domain.TaskType, error)
	CreateField(ctx context.Context, field *domain.TaskTypeField) error
	SetFieldActive(ctx context.Context, taskTypeID, fieldID uuid.UUID, active bool) error
	CreateOption(ctx context.Context, option *domain.TaskTypeFieldOption) error
	CreateEquipment(ctx context.Context, equipment *domain.TaskTypeEquipment) error
	DeleteEquipment(ctx context.Context, id uuid.UUID) error
	CreateServiceGroup(ctx context.Context, group *domain.TaskTypeServiceGroup) error
	CreateService(ctx context.Context, service *domain.TaskTypeService) error
	DeleteService(ctx context.Context, id uuid.UUID) error
	CreateProduct(ctx context.Context, product *domain.TaskTypeProduct) error
	DeleteProduct(ctx context.Context, id uuid.UUID) error
	CountTasks(ctx context.Context, taskTypeID uuid.UUID) (int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// AttachmentRepository — доступ к вложениям заказов и задач.
type AttachmentRepository interface {
	Create(ctx context.Context, attachment *domain.Attachment) error
	ListByOwner(
		ctx context.Context,
		ownerType domain.AttachmentOwnerType,
		ownerID uuid.UUID,
	) ([]domain.Attachment, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Attachment, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// UserRepository — доступ к пользователям.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context, filter UserFilter) ([]domain.User, int64, error)
}

// CompetencyRepository — доступ к join-таблице компетенций инженеров.
type CompetencyRepository interface {
	Replace(ctx context.Context, userID uuid.UUID, taskTypeIDs []uuid.UUID) error
	ListTaskTypeIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}

// ServiceRepository — доступ к каталогу услуг.
type ServiceRepository interface {
	Create(ctx context.Context, service *domain.Service) error
	Update(ctx context.Context, service *domain.Service) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Service, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Service, error)
	List(ctx context.Context, filter ServiceFilter) ([]domain.Service, int64, error)
}

// OrderRepository — доступ к заказам-корзинам.
type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	Update(ctx context.Context, order *domain.Order) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateItem(ctx context.Context, item *domain.OrderItem) error
	UpdateItemPrice(ctx context.Context, item *domain.OrderItem) error
	UpdateEquipment(ctx context.Context, order *domain.Order) error
	AddEquipment(ctx context.Context, equipment *domain.OrderEquipment) error
	AddProduct(ctx context.Context, product *domain.OrderProduct) error
	UpdateProduct(ctx context.Context, product *domain.OrderProduct) error
	AddPaymentOperation(ctx context.Context, operation *domain.OrderPaymentOperation) error
	AddExtraCharge(ctx context.Context, extra *domain.OrderExtraCharge) error
	DeleteExtraCharge(ctx context.Context, orderID, extraID uuid.UUID) error
	FindProduct(ctx context.Context, orderID, productID uuid.UUID) (*domain.OrderProduct, error)
	DeleteProduct(ctx context.Context, product *domain.OrderProduct) error
	RecalculateTotal(ctx context.Context, orderID uuid.UUID) error
	UpdateWithItems(ctx context.Context, order *domain.Order) error
	UpdateWithHistory(ctx context.Context, order *domain.Order, history *domain.OrderStatusHistory) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	FindByPublicToken(ctx context.Context, token string) (*domain.Order, error)
	List(ctx context.Context, filter OrderFilter) ([]domain.Order, int64, error)
	AddStatusHistory(ctx context.Context, history *domain.OrderStatusHistory) error
}

// ReturnRepository — доступ к отдельным возвратам по заказам.
type ReturnRepository interface {
	Create(ctx context.Context, item *domain.OrderReturn) error
	Update(ctx context.Context, item *domain.OrderReturn) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.OrderReturn, error)
	FindLatestByTask(ctx context.Context, taskID uuid.UUID) (*domain.OrderReturn, error)
	FindByOrderProduct(ctx context.Context, orderProductID uuid.UUID) (*domain.OrderReturn, error)
	ListByOrder(ctx context.Context, orderID uuid.UUID) ([]domain.OrderReturn, error)
}

// OrderItemRepository — доступ к позициям заказов.
type OrderItemRepository interface {
	Create(ctx context.Context, item *domain.OrderItem) error
	Update(ctx context.Context, item *domain.OrderItem) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.OrderItem, error)
	ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// OrderStatusHistoryRepository — доступ к истории статусов заказов.
type OrderStatusHistoryRepository interface {
	Create(ctx context.Context, history *domain.OrderStatusHistory) error
	ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]domain.OrderStatusHistory, error)
}

// NotificationRepository — доступ к уведомлениям.
type NotificationRepository interface {
	Create(ctx context.Context, notification *domain.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error)
	ListByUser(ctx context.Context, userID uuid.UUID, filter NotificationFilter) ([]domain.Notification, int64, error)
	CountUnread(ctx context.Context, userID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*domain.Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error)
}

// RefreshTokenRepository — доступ к серверным сессиям.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	FindActiveByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID, at time.Time) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// PasswordResetTokenRepository — доступ к одноразовым токенам сброса пароля.
type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token *domain.PasswordResetToken) error
	FindActiveByHash(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) error
	InvalidateForUser(ctx context.Context, userID uuid.UUID, at time.Time) (int64, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// ProductRepository — доступ к комплектующим.
type ProductRepository interface {
	Create(ctx context.Context, product *domain.Product) error
	Update(ctx context.Context, product *domain.Product) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	FindByBarcode(ctx context.Context, barcode string) (*domain.Product, error)
	FindByAnyBarcode(ctx context.Context, barcode string) (*domain.Product, error)
	List(ctx context.Context, filter ProductFilter) ([]domain.Product, int64, error)
	AssignTypeByExternalIDs(
		ctx context.Context,
		externalIDs []string,
		productTypeID uint64,
	) (matched, updated int64, err error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// ActionRepository — доступ к действиям обслуживания.
type ActionRepository interface {
	Create(ctx context.Context, action *domain.Action) error
	Update(ctx context.Context, action *domain.Action) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Action, error)
	FindByBarcode(ctx context.Context, barcode string) (*domain.Action, error)
	List(ctx context.Context, filter ActionFilter) ([]domain.Action, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

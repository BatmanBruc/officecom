package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

// OrderManagementService — операции заказов, подключённые к HTTP-слою.
type OrderManagementService interface {
	Create(ctx context.Context, input service.CreateOrderInput) (*domain.Order, error)
	List(ctx context.Context, input service.ListOrdersInput) ([]domain.Order, int64, error)
	ExportOrders(ctx context.Context, input service.ListOrdersInput) ([]domain.Order, error)
	Get(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID) (*domain.Order, error)
	Update(ctx context.Context, input service.UpdateOrderInput) (*domain.Order, error)
	Delete(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID) error
	SetStatus(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID uuid.UUID,
		status domain.OrderStatus,
		comment string,
	) (*domain.Order, error)
	Assign(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID, engineerID uuid.UUID,
	) (*domain.Order, error)
	CompleteItem(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID, itemID uuid.UUID,
		workDone string,
	) (*domain.Order, error)
	UpdateItemPrice(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID, itemID uuid.UUID,
		newPrice float64,
		comment string,
	) (*domain.Order, error)
	AddProduct(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID, productID uuid.UUID,
		equipmentID *uint64,
		quantity int,
	) (*domain.Order, error)
	RemoveProduct(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID, orderProductID uuid.UUID,
	) (*domain.Order, error)
	ConfirmPayment(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID) (*domain.Order, error)
	IssueEquipment(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID, productIDs []uuid.UUID) (*domain.Order, error)
	RecordPayment(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID, amount float64, method, comment string) (*domain.Order, error)
	RecordRefund(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID, amount float64, method, comment string) (*domain.Order, error)
	AddExtraCharge(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID, amount float64, comment string) (*domain.Order, error)
	RemoveExtraCharge(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID, extraID uuid.UUID) (*domain.Order, error)
	CreateProductReturn(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID uuid.UUID,
		input service.CreateProductReturnInput,
	) (*domain.Order, error)
	UpdateReturn(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		orderID, returnID uuid.UUID,
		input service.UpdateReturnInput,
	) (*domain.Order, error)
	GetPublic(ctx context.Context, token string) (*service.PublicOrder, error)
}

// OrderManagementHandler — обработчики заказов.
type OrderManagementHandler struct {
	orders OrderManagementService
}

// NewOrderManagementHandler создаёт обработчик заказов.
func NewOrderManagementHandler(orders OrderManagementService) *OrderManagementHandler {
	return &OrderManagementHandler{orders: orders}
}

type createOrderRequest struct {
	ClientID        *uuid.UUID                `json:"client_id"`
	EngineerID      *uuid.UUID                `json:"engineer_id"`
	Draft           bool                      `json:"draft"`
	DraftID         *uuid.UUID                `json:"draft_id"`
	Items           []createOrderItemInput    `json:"items"`
	Tasks           []createTaskRequest       `json:"tasks"`
	Products        []createOrderProductInput `json:"products"`
	Equipment       []orderEquipmentInput     `json:"equipment"`
	ContactName     string                    `json:"contact_name"`
	ContactPhone    string                    `json:"contact_phone"`
	FulfillmentType domain.FulfillmentType    `json:"fulfillment_type"`
	Address         string                    `json:"address"`
	Comment         string                    `json:"comment"`
	IsAsap          bool                      `json:"is_asap"`
	WorkStartDate   *time.Time                `json:"work_start_date"`
	DueDate         *time.Time                `json:"due_date"`
	PaymentMethod   domain.PaymentMethod      `json:"payment_method"`
}

type orderEquipmentInput struct {
	Name         string  `json:"name"`
	Model        string  `json:"model"`
	Barcode      string  `json:"barcode"`
	SerialNumber string  `json:"serial_number"`
	Comment      string  `json:"comment"`
	TypeID       *uint64 `json:"type_id"`
}

type createOrderItemInput struct {
	ServiceID uuid.UUID         `json:"service_id"`
	Comment   string            `json:"comment"`
	Options   map[string]string `json:"options"`
	Quantity  int               `json:"quantity"`
}

type createOrderProductInput struct {
	ProductID   *uuid.UUID `json:"product_id"`
	EquipmentID *uint64    `json:"equipment_id"`
	Quantity    int        `json:"quantity"`
}

type updateOrderRequest struct {
	Status             *domain.OrderStatus     `json:"status"`
	ClientID           *uuid.UUID              `json:"client_id"`
	Items              *[]createOrderItemInput `json:"items"`
	Equipment          *[]orderEquipmentInput  `json:"equipment"`
	ContactName        *string                 `json:"contact_name"`
	ContactPhone       *string                 `json:"contact_phone"`
	FulfillmentType    *domain.FulfillmentType `json:"fulfillment_type"`
	Address            *string                 `json:"address"`
	Comment            *string                 `json:"comment"`
	IsAsap             *bool                   `json:"is_asap"`
	WorkStartDate      *time.Time              `json:"work_start_date"`
	ClearWorkStartDate bool                    `json:"clear_work_start_date"`
	DueDate            *time.Time              `json:"due_date"`
	ClearDueDate       bool                    `json:"clear_due_date"`
}

type assignOrderRequest struct {
	EngineerID string `json:"engineer_id"`
}

type setOrderStatusRequest struct {
	Status  domain.OrderStatus `json:"status"`
	Comment string             `json:"comment"`
}

type createReturnRequest struct {
	TargetType     domain.ReturnTargetType `json:"target_type"`
	OrderProductID *uuid.UUID              `json:"order_product_id"`
	Reason         string                  `json:"reason"`
	Final          bool                    `json:"final"`
	Amount         float64                 `json:"amount"`
}

type updateReturnRequest struct {
	Reason *string  `json:"reason"`
	Final  *bool    `json:"final"`
	Amount *float64 `json:"amount"`
}

type completeOrderItemRequest struct {
	WorkDone string `json:"work_done"`
}

type updateItemPriceRequest struct {
	Price   float64 `json:"price"`
	Comment string  `json:"comment"`
}

type addOrderProductRequest struct {
	ProductID   *uuid.UUID `json:"product_id"`
	EquipmentID *uint64    `json:"equipment_id"`
	Quantity    int        `json:"quantity"`
}

// List — GET /orders.
func (h *OrderManagementHandler) List(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var status *domain.OrderStatus
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		parsed := domain.OrderStatus(raw)
		if !parsed.Valid() {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный статус")
			return
		}
		status = &parsed
	}

	clientID, ok := optionalUUIDQuery(c, "client_id")
	if !ok {
		return
	}
	engineerID, ok := optionalUUIDQuery(c, "engineer_id")
	if !ok {
		return
	}
	serviceID, ok := optionalUUIDQuery(c, "service_id")
	if !ok {
		return
	}

	var isAsap *bool
	if raw := strings.TrimSpace(c.Query("is_asap")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "is_asap должен быть true или false")
			return
		}
		isAsap = &parsed
	}

	dateFrom, ok := optionalDateQuery(c, "date_from")
	if !ok {
		return
	}
	dateTo, ok := optionalDateQuery(c, "date_to")
	if !ok {
		return
	}
	if dateFrom != nil && dateTo != nil && dateTo.Before(*dateFrom) {
		response.Error(c, http.StatusBadRequest, "invalid_request", "date_to не может быть раньше date_from")
		return
	}

	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "page должен быть положительным числом")
			return
		}
		page = parsed
	}

	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			response.Error(c, http.StatusBadRequest, "invalid_request", "limit должен быть от 1 до 100")
			return
		}
		limit = parsed
	}

	orders, total, err := h.orders.List(c.Request.Context(), service.ListOrdersInput{
		ActorID:    claims.UserID,
		ActorRole:  claims.Role,
		Status:     status,
		ClientID:   clientID,
		EngineerID: engineerID,
		ServiceID:  serviceID,
		IsAsap:     isAsap,
		Search:     c.Query("search"),
		DateFrom:   dateFrom,
		DateTo:     dateTo,
		Page: repository.Page{
			Offset: (page - 1) * limit,
			Limit:  limit,
		},
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if orders == nil {
		orders = []domain.Order{}
	}

	response.JSON(c, http.StatusOK, gin.H{
		"items": orders,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// Create — POST /orders.
func (h *OrderManagementHandler) Create(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var request createOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	items := make([]service.CreateOrderItemInput, 0, len(request.Items))
	for _, item := range request.Items {
		items = append(items, service.CreateOrderItemInput{
			ServiceID: item.ServiceID,
			Comment:   item.Comment,
			Options:   item.Options,
			Quantity:  item.Quantity,
		})
	}
	equipment := make([]service.OrderEquipmentInput, 0, len(request.Equipment))
	for _, item := range request.Equipment {
		equipment = append(equipment, service.OrderEquipmentInput{
			Name:         item.Name,
			Model:        item.Model,
			Barcode:      item.Barcode,
			SerialNumber: item.SerialNumber,
			Comment:      item.Comment,
			TypeID:       item.TypeID,
		})
	}
	tasks := make([]service.CreateOrderTaskInput, 0, len(request.Tasks))
	for _, item := range request.Tasks {
		serviceSelections := make([]service.TaskServiceSelection, 0, len(item.ServiceSelections))
		for _, selection := range item.ServiceSelections {
			serviceSelections = append(serviceSelections, service.TaskServiceSelection{
				TaskTypeServiceID: selection.TaskTypeServiceID,
				ServiceID:         selection.ServiceID,
				Quantity:          selection.Quantity,
				Options:           selection.Options,
			})
		}
		productSelections := make([]service.TaskProductSelection, 0, len(item.ProductSelections))
		for _, selection := range item.ProductSelections {
			productSelections = append(productSelections, service.TaskProductSelection{
				TaskTypeProductID: selection.TaskTypeProductID,
				ProductID:         selection.ProductID,
			})
		}
		tasks = append(tasks, service.CreateOrderTaskInput{
			TaskTypeID:        item.TaskTypeID,
			EngineerID:        item.EngineerID,
			EquipmentIDs:      item.EquipmentIDs,
			ServiceSelections: serviceSelections,
			ProductSelections: productSelections,
			Comment:           item.Comment,
			DueDate:           item.DueDate,
			Attributes:        item.Attributes,
		})
	}

	products := make([]service.CreateOrderProductInput, 0, len(request.Products))
	for _, item := range request.Products {
		products = append(products, service.CreateOrderProductInput{
			ProductID:   item.ProductID,
			EquipmentID: item.EquipmentID,
			Quantity:    item.Quantity,
		})
	}

	order, err := h.orders.Create(c.Request.Context(), service.CreateOrderInput{
		ActorID:         claims.UserID,
		ActorRole:       claims.Role,
		ClientID:        request.ClientID,
		EngineerID:      request.EngineerID,
		Draft:           request.Draft,
		DraftID:         request.DraftID,
		Items:           items,
		Tasks:           tasks,
		Products:        products,
		Equipment:       equipment,
		ContactName:     request.ContactName,
		ContactPhone:    request.ContactPhone,
		FulfillmentType: request.FulfillmentType,
		Address:         request.Address,
		Comment:         request.Comment,
		IsAsap:          request.IsAsap,
		WorkStartDate:   request.WorkStartDate,
		DueDate:         request.DueDate,
		PaymentMethod:   request.PaymentMethod,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	response.JSON(c, http.StatusCreated, order)
}

// Get — GET /orders/:orderID.
func (h *OrderManagementHandler) Get(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	orderID, ok := orderIDParam(c)
	if !ok {
		return
	}

	order, err := h.orders.Get(c.Request.Context(), claims.UserID, claims.Role, orderID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// Update — PATCH /orders/:orderID.
func (h *OrderManagementHandler) Update(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	orderID, ok := orderIDParam(c)
	if !ok {
		return
	}

	var request updateOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	if request.Status != nil {
		response.Error(
			c,
			http.StatusUnprocessableEntity,
			"validation_error",
			"Статус меняется отдельными действиями: take/assign/complete/cancel",
		)
		return
	}

	var items *[]service.CreateOrderItemInput
	if request.Items != nil {
		converted := make([]service.CreateOrderItemInput, 0, len(*request.Items))
		for _, item := range *request.Items {
			converted = append(converted, service.CreateOrderItemInput{
				ServiceID: item.ServiceID,
				Comment:   item.Comment,
				Options:   item.Options,
				Quantity:  item.Quantity,
			})
		}
		items = &converted
	}

	var equipment *[]service.OrderEquipmentInput
	if request.Equipment != nil {
		converted := make([]service.OrderEquipmentInput, 0, len(*request.Equipment))
		for _, item := range *request.Equipment {
			converted = append(converted, service.OrderEquipmentInput{
				Name:         item.Name,
				Model:        item.Model,
				Barcode:      item.Barcode,
				SerialNumber: item.SerialNumber,
				Comment:      item.Comment,
				TypeID:       item.TypeID,
			})
		}
		equipment = &converted
	}

	order, err := h.orders.Update(c.Request.Context(), service.UpdateOrderInput{
		ActorID:            claims.UserID,
		ActorRole:          claims.Role,
		OrderID:            orderID,
		ClientID:           request.ClientID,
		Items:              items,
		Equipment:          equipment,
		ContactName:        request.ContactName,
		ContactPhone:       request.ContactPhone,
		FulfillmentType:    request.FulfillmentType,
		Address:            request.Address,
		Comment:            request.Comment,
		IsAsap:             request.IsAsap,
		WorkStartDate:      request.WorkStartDate,
		ClearWorkStartDate: request.ClearWorkStartDate,
		DueDate:            request.DueDate,
		ClearDueDate:       request.ClearDueDate,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// SetStatus — POST /orders/:orderID/status.
func (h *OrderManagementHandler) SetStatus(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}

	var request setOrderStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	order, err := h.orders.SetStatus(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		request.Status,
		request.Comment,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// Assign — POST /orders/:orderID/assign.
func (h *OrderManagementHandler) Assign(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}

	var request assignOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	engineerID, err := uuid.Parse(strings.TrimSpace(request.EngineerID))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный engineer_id")
		return
	}

	order, err := h.orders.Assign(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		engineerID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// CompleteItem — POST /orders/:orderID/items/:itemID/complete.
func (h *OrderManagementHandler) CompleteItem(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	itemID, err := uuid.Parse(c.Param("itemID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор услуги")
		return
	}

	var request completeOrderItemRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	order, err := h.orders.CompleteItem(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		itemID,
		request.WorkDone,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// UpdateItemPrice — PATCH /orders/:orderID/items/:itemID/price.
func (h *OrderManagementHandler) UpdateItemPrice(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	itemID, err := uuid.Parse(c.Param("itemID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор услуги")
		return
	}

	var request updateItemPriceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	order, err := h.orders.UpdateItemPrice(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		itemID,
		request.Price,
		request.Comment,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// AddProduct — POST /orders/:orderID/products.
func (h *OrderManagementHandler) AddProduct(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	orderID, ok := orderIDParam(c)
	if !ok {
		return
	}
	var request addOrderProductRequest
	if err := c.ShouldBindJSON(&request); err != nil || (request.ProductID == nil && request.EquipmentID == nil) {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Укажите product_id или equipment_id")
		return
	}
	productID := uuid.Nil
	if request.ProductID != nil {
		productID = *request.ProductID
	}
	order, err := h.orders.AddProduct(
		c.Request.Context(), claims.UserID, claims.Role, orderID, productID, request.EquipmentID, request.Quantity,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, order)
}

// RemoveProduct — DELETE /orders/:orderID/products/:productID.
func (h *OrderManagementHandler) RemoveProduct(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	orderID, ok := orderIDParam(c)
	if !ok {
		return
	}
	productID, err := uuid.Parse(c.Param("productID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "productID должен быть UUID")
		return
	}
	order, err := h.orders.RemoveProduct(
		c.Request.Context(), claims.UserID, claims.Role, orderID, productID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// CreateReturn — POST /orders/:orderID/returns.
func (h *OrderManagementHandler) CreateReturn(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}

	var request createReturnRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	if request.TargetType != "" && request.TargetType != domain.ReturnTargetProduct {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Возврат задачи оформляется через смену статуса задачи")
		return
	}
	if request.OrderProductID == nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "order_product_id обязателен")
		return
	}

	order, err := h.orders.CreateProductReturn(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		service.CreateProductReturnInput{
			OrderProductID: *request.OrderProductID,
			Reason:         request.Reason,
			Final:          request.Final,
			Amount:         request.Amount,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, order)
}

// UpdateReturn — PATCH /orders/:orderID/returns/:returnID.
func (h *OrderManagementHandler) UpdateReturn(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	returnID, err := uuid.Parse(c.Param("returnID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Идентификатор возврата должен быть UUID")
		return
	}

	var request updateReturnRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}

	order, err := h.orders.UpdateReturn(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		returnID,
		service.UpdateReturnInput{
			Reason: request.Reason,
			Final:  request.Final,
			Amount: request.Amount,
		},
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// ConfirmPayment — POST /orders/:orderID/confirm-payment.
func (h *OrderManagementHandler) ConfirmPayment(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}

	order, err := h.orders.ConfirmPayment(c.Request.Context(), claims.UserID, claims.Role, orderID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

type issueEquipmentRequest struct {
	ProductIDs []uuid.UUID `json:"product_ids"`
}

// IssueEquipment — POST /orders/:orderID/equipment/issue.
func (h *OrderManagementHandler) IssueEquipment(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	var request issueEquipmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	order, err := h.orders.IssueEquipment(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		request.ProductIDs,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

type recordPaymentRequest struct {
	Amount  float64 `json:"amount"`
	Method  string  `json:"method"`
	Comment string  `json:"comment"`
}

// RecordPayment — POST /orders/:orderID/payments.
func (h *OrderManagementHandler) RecordPayment(c *gin.Context) {
	h.recordPaymentOperation(c, false)
}

// RecordRefund — POST /orders/:orderID/refunds.
func (h *OrderManagementHandler) RecordRefund(c *gin.Context) {
	h.recordPaymentOperation(c, true)
}

func (h *OrderManagementHandler) recordPaymentOperation(c *gin.Context, refund bool) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	var request recordPaymentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	var (
		order *domain.Order
		err   error
	)
	if refund {
		order, err = h.orders.RecordRefund(
			c.Request.Context(),
			claims.UserID,
			claims.Role,
			orderID,
			request.Amount,
			request.Method,
			request.Comment,
		)
	} else {
		order, err = h.orders.RecordPayment(
			c.Request.Context(),
			claims.UserID,
			claims.Role,
			orderID,
			request.Amount,
			request.Method,
			request.Comment,
		)
	}
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

type addOrderExtraChargeRequest struct {
	Amount  float64 `json:"amount"`
	Comment string  `json:"comment"`
}

// AddExtraCharge — POST /orders/:orderID/extra-charges.
func (h *OrderManagementHandler) AddExtraCharge(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	var request addOrderExtraChargeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	order, err := h.orders.AddExtraCharge(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		request.Amount,
		request.Comment,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// RemoveExtraCharge — DELETE /orders/:orderID/extra-charges/:extraID.
func (h *OrderManagementHandler) RemoveExtraCharge(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	extraID, err := uuid.Parse(c.Param("extraID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "extraID должен быть UUID")
		return
	}
	order, err := h.orders.RemoveExtraCharge(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		orderID,
		extraID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

// Delete — DELETE /orders/:orderID.
func (h *OrderManagementHandler) Delete(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	claims, orderID, ok := h.actorAndOrder(c)
	if !ok {
		return
	}
	if err := h.orders.Delete(c.Request.Context(), claims.UserID, claims.Role, orderID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Public — GET /public/orders/:token.
func (h *OrderManagementHandler) Public(c *gin.Context) {
	if h.unavailable(c) {
		return
	}

	order, err := h.orders.GetPublic(c.Request.Context(), c.Param("token"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, order)
}

func (h *OrderManagementHandler) unavailable(c *gin.Context) bool {
	if h.orders == nil {
		response.Error(c, http.StatusServiceUnavailable, "not_configured", "Сервис заказов недоступен")
		return true
	}
	return false
}

func (h *OrderManagementHandler) actorAndOrder(c *gin.Context) (*auth.Claims, uuid.UUID, bool) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return nil, uuid.Nil, false
	}
	orderID, ok := orderIDParam(c)
	if !ok {
		return nil, uuid.Nil, false
	}
	return claims, orderID, true
}

func orderIDParam(c *gin.Context) (uuid.UUID, bool) {
	orderID, err := uuid.Parse(c.Param("orderID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный идентификатор заказа")
		return uuid.Nil, false
	}
	return orderID, true
}

func optionalUUIDQuery(c *gin.Context, name string) (*uuid.UUID, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный "+name)
		return nil, false
	}
	return &parsed, true
}

var orderDateLocation = time.FixedZone("Asia/Vladivostok", 10*60*60)

func optionalDateQuery(c *gin.Context, name string) (*time.Time, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parsed, err := time.ParseInLocation("2006-01-02", raw, orderDateLocation)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", name+" должен быть в формате YYYY-MM-DD")
		return nil, false
	}
	return &parsed, true
}

func bindOptionalJSON(c *gin.Context, dst any) bool {
	if c.Request.ContentLength == 0 {
		return true
	}
	if err := c.ShouldBindJSON(dst); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return false
	}
	return true
}

func notImplementedAction(c *gin.Context, action string) {
	response.Error(
		c,
		http.StatusNotImplemented,
		"not_implemented",
		"Действие «"+action+"» ещё не реализовано",
	)
}

package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/service"
)

type orderExportResponse struct {
	ExportedAt time.Time     `json:"exported_at"`
	Count      int           `json:"count"`
	Orders     []orderExport `json:"orders"`
}

type orderExport struct {
	ID                 uuid.UUID              `json:"id"`
	Number             string                 `json:"number,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	ClientName         string                 `json:"client_name,omitempty"`
	ContactName        string                 `json:"contact_name"`
	ContactPhone       string                 `json:"contact_phone"`
	Status             domain.OrderStatus     `json:"status"`
	StatusLabel        string                 `json:"status_label"`
	PaymentStatus      domain.PaymentStatus   `json:"payment_status"`
	PaymentStatusLabel string                 `json:"payment_status_label"`
	TotalPrice         float64                `json:"total_price"`
	PaidAmount         float64                `json:"paid_amount"`
	RefundedAmount     float64                `json:"refunded_amount"`
	FulfillmentType    domain.FulfillmentType `json:"fulfillment_type"`
	Address            string                 `json:"address"`
	Services           []orderExportLine      `json:"services"`
	Products           []orderExportLine      `json:"products"`
}

type orderExportLine struct {
	ID           string  `json:"id,omitempty"`
	ExternalID   string  `json:"external_id"`
	Source       string  `json:"source"`
	TaskID       string  `json:"task_id,omitempty"`
	TaskTypeName string  `json:"task_type_name,omitempty"`
	Name         string  `json:"name"`
	Quantity     int     `json:"quantity"`
	Unit         string  `json:"unit,omitempty"`
	UnitPrice    float64 `json:"unit_price"`
	TotalPrice   float64 `json:"total_price"`
}

// ExportOrders — GET /orders/export.
func (h *OrderManagementHandler) ExportOrders(c *gin.Context) {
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

	orders, err := h.orders.ExportOrders(c.Request.Context(), service.ListOrdersInput{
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
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	exported := make([]orderExport, 0, len(orders))
	for index := range orders {
		order := &orders[index]
		exported = append(exported, buildOrderExport(order))
	}
	c.Header(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="orders-%s.json"`, time.Now().UTC().Format("20060102-150405")),
	)
	response.JSON(c, http.StatusOK, orderExportResponse{
		ExportedAt: time.Now().UTC(),
		Count:      len(exported),
		Orders:     exported,
	})
}

func buildOrderExport(order *domain.Order) orderExport {
	result := orderExport{
		ID:                 order.ID,
		Number:             order.Number,
		CreatedAt:          order.CreatedAt,
		ContactName:        order.ContactName,
		ContactPhone:       order.ContactPhone,
		Status:             order.Status,
		StatusLabel:        order.Status.Label(),
		PaymentStatus:      order.PaymentStatus,
		PaymentStatusLabel: paymentStatusLabel(order.PaymentStatus),
		TotalPrice:         order.TotalPrice,
		PaidAmount:         order.PaidAmount,
		RefundedAmount:     order.RefundedAmount,
		FulfillmentType:    order.FulfillmentType,
		Address:            order.Address,
		Services:           make([]orderExportLine, 0),
		Products:           make([]orderExportLine, 0),
	}
	if order.Client != nil {
		result.ClientName = order.Client.DisplayName()
	}
	for _, item := range order.Items {
		externalID := ""
		if item.Service != nil {
			externalID = item.Service.ExternalID
		}
		result.Services = append(result.Services, orderExportLine{
			ID:         item.ID.String(),
			ExternalID: externalID,
			Source:     "order",
			Name:       item.ServiceName,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
		})
	}
	for _, product := range order.Products {
		unit := product.Unit
		if unit == "" {
			unit = "шт"
		}
		externalID := ""
		if product.Product != nil {
			externalID = product.Product.ExternalID
		}
		id := product.ID.String()
		result.Products = append(result.Products, orderExportLine{
			ID:         id,
			ExternalID: externalID,
			Source:     "order",
			Name:       product.ProductName,
			Quantity:   product.Quantity,
			Unit:       unit,
			UnitPrice:  product.UnitPrice,
			TotalPrice: product.TotalPrice,
		})
	}
	for _, task := range order.Tasks {
		for _, service := range task.Services {
			externalID := ""
			if service.Service != nil {
				externalID = service.Service.ExternalID
			}
			result.Services = append(result.Services, orderExportLine{
				ID:           strconv.FormatUint(service.ID, 10),
				ExternalID:   externalID,
				Source:       "task",
				TaskID:       task.ID.String(),
				TaskTypeName: task.TaskTypeName,
				Name:         service.ServiceName,
				Quantity:     service.Quantity,
				UnitPrice:    service.UnitPrice,
				TotalPrice:   service.TotalPrice,
			})
		}
		for _, product := range task.Products {
			unit := product.Unit
			if unit == "" {
				unit = "шт"
			}
			externalID := ""
			if product.Product != nil {
				externalID = product.Product.ExternalID
			}
			result.Products = append(result.Products, orderExportLine{
				ID:           strconv.FormatUint(product.ID, 10),
				ExternalID:   externalID,
				Source:       "task",
				TaskID:       task.ID.String(),
				TaskTypeName: task.TaskTypeName,
				Name:         product.ProductName,
				Quantity:     product.Quantity,
				Unit:         unit,
				UnitPrice:    product.UnitPrice,
				TotalPrice:   product.TotalPrice,
			})
		}
	}
	return result
}

func paymentStatusLabel(status domain.PaymentStatus) string {
	switch status {
	case domain.PaymentStatusUnpaid:
		return "Не оплачен"
	case domain.PaymentStatusPartiallyPaid:
		return "Частично оплачен"
	case domain.PaymentStatusPaid:
		return "Оплачен"
	case domain.PaymentStatusPartialRefunded:
		return "Частичный возврат"
	case domain.PaymentStatusRefunded:
		return "Возврат"
	default:
		return string(status)
	}
}

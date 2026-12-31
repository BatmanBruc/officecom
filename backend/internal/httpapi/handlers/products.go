package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
	"officecom/backend/internal/service"
)

type productResponse struct {
	ID              uuid.UUID           `json:"id"`
	Barcode         string              `json:"barcode"`
	Name            string              `json:"name"`
	Price           float64             `json:"price"`
	Unit            string              `json:"unit"`
	Manufacturer    string              `json:"manufacturer"`
	ExternalID      string              `json:"external_id"`
	ExternalBarcode string              `json:"external_barcode"`
	Attributes      domain.JSONB        `json:"attributes"`
	ProductTypeID   *uint64             `json:"product_type_id,omitempty"`
	ProductType     *domain.ProductType `json:"product_type,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

func newProductResponse(product domain.Product) productResponse {
	return productResponse{
		ID:              product.ID,
		Barcode:         product.Barcode,
		Name:            product.Name,
		Price:           product.Price,
		Unit:            product.Unit,
		Manufacturer:    product.Manufacturer,
		ExternalID:      product.ExternalID,
		ExternalBarcode: product.ExternalBarcode,
		Attributes:      product.Attributes,
		ProductTypeID:   product.ProductTypeID,
		ProductType:     product.ProductType,
		CreatedAt:       product.CreatedAt,
		UpdatedAt:       product.UpdatedAt,
	}
}

// ProductService — операции со справочником комплектующих.
type ProductService interface {
	ListProducts(
		ctx context.Context,
		filter repository.ProductFilter,
	) ([]domain.Product, int64, error)
	GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	CreateProduct(ctx context.Context, input service.CreateProductInput) (*domain.Product, error)
	UpdateProduct(ctx context.Context, input service.UpdateProductInput) (*domain.Product, error)
	AssignProductTypeByCodes(
		ctx context.Context,
		typeCode string,
		assignments []service.ProductTypeAssignment,
	) (service.ProductTypeAssignmentResult, error)
}

// ProductHandler — HTTP-обработчики комплектующих.
type ProductHandler struct {
	service ProductService
}

// NewProductHandler создаёт обработчик комплектующих.
func NewProductHandler(productService ProductService) *ProductHandler {
	return &ProductHandler{service: productService}
}

type createProductRequest struct {
	Barcode         string         `json:"barcode"`
	Name            string         `json:"name"`
	Price           float64        `json:"price"`
	Unit            string         `json:"unit"`
	Manufacturer    string         `json:"manufacturer"`
	ExternalID      string         `json:"external_id"`
	ExternalBarcode string         `json:"external_barcode"`
	ProductTypeID   *uint64        `json:"product_type_id"`
	Attributes      map[string]any `json:"attributes"`
}

type updateProductRequest struct {
	Barcode         *string         `json:"barcode"`
	Name            *string         `json:"name"`
	Price           *float64        `json:"price"`
	Unit            *string         `json:"unit"`
	Manufacturer    *string         `json:"manufacturer"`
	ExternalID      *string         `json:"external_id"`
	ExternalBarcode *string         `json:"external_barcode"`
	ProductTypeID   *uint64         `json:"product_type_id"`
	Attributes      *map[string]any `json:"attributes"`
}

type assignProductTypeRequest struct {
	TypeCode string                          `json:"type_code"`
	Items    []service.ProductTypeAssignment `json:"items"`
}

// List возвращает комплектующие.
func (h *ProductHandler) List(c *gin.Context) {
	page, pageNumber, limit, ok := parseListPagination(c)
	if !ok {
		return
	}
	var productTypeID *uint64
	rawTypeID := strings.TrimSpace(c.Query("product_type_id"))
	if rawTypeID == "" {
		rawTypeID = strings.TrimSpace(c.Query("type_id"))
	}
	if rawTypeID != "" {
		value, err := strconv.ParseUint(rawTypeID, 10, 64)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "product_type_id должен быть числом")
			return
		}
		productTypeID = &value
	}

	products, total, err := h.service.ListProducts(c.Request.Context(), repository.ProductFilter{
		Search:        strings.TrimSpace(c.Query("search")),
		ProductTypeID: productTypeID,
		Page:          page,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	responseItems := make([]productResponse, 0, len(products))
	for _, product := range products {
		responseItems = append(responseItems, newProductResponse(product))
	}

	response.JSON(c, http.StatusOK, gin.H{
		"items": responseItems,
		"total": total,
		"page":  pageNumber,
		"limit": limit,
	})
}

// Get возвращает комплектующую по ID.
func (h *ProductHandler) Get(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "productID")
	if !ok {
		return
	}

	product, err := h.service.GetProduct(c.Request.Context(), productID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, newProductResponse(*product))
}

// Create добавляет товар в справочник.
func (h *ProductHandler) Create(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	var request createProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	product, err := h.service.CreateProduct(c.Request.Context(), service.CreateProductInput{
		ActorRole:       claims.Role,
		Barcode:         request.Barcode,
		Name:            request.Name,
		Price:           request.Price,
		Unit:            request.Unit,
		Manufacturer:    request.Manufacturer,
		ExternalID:      request.ExternalID,
		ExternalBarcode: request.ExternalBarcode,
		ProductTypeID:   request.ProductTypeID,
		Attributes:      request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, newProductResponse(*product))
}

// Update изменяет товар в справочнике.
func (h *ProductHandler) Update(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	productID, ok := parseUUIDParam(c, "productID")
	if !ok {
		return
	}
	var request updateProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
		return
	}
	product, err := h.service.UpdateProduct(c.Request.Context(), service.UpdateProductInput{
		ActorRole:       claims.Role,
		ProductID:       productID,
		Barcode:         request.Barcode,
		Name:            request.Name,
		Price:           request.Price,
		Unit:            request.Unit,
		Manufacturer:    request.Manufacturer,
		ExternalID:      request.ExternalID,
		ExternalBarcode: request.ExternalBarcode,
		ProductTypeID:   request.ProductTypeID,
		Attributes:      request.Attributes,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, newProductResponse(*product))
}

// AssignType назначает тип товарам по их кодам.
// Поддерживаются два формата тела:
//   - JSON-массив элементов, а код типа в query-параметре type_code;
//   - объект {"type_code":"toner","items":[...]}.
func (h *ProductHandler) AssignType(c *gin.Context) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Не удалось прочитать тело запроса")
		return
	}
	body := bytes.TrimSpace(raw)
	if len(body) == 0 {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Пустое тело запроса")
		return
	}

	typeCode := strings.TrimSpace(c.Query("type_code"))
	var assignments []service.ProductTypeAssignment
	if body[0] == '[' {
		if err := json.Unmarshal(body, &assignments); err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
			return
		}
	} else {
		var request assignProductTypeRequest
		if err := json.Unmarshal(body, &request); err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_request", "Некорректный JSON")
			return
		}
		if strings.TrimSpace(request.TypeCode) != "" {
			typeCode = strings.TrimSpace(request.TypeCode)
		}
		assignments = request.Items
	}

	result, err := h.service.AssignProductTypeByCodes(
		c.Request.Context(),
		typeCode,
		assignments,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, result)
}

package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/repository"
)

type productResponse struct {
	ID            uuid.UUID           `json:"id"`
	Barcode       string              `json:"barcode"`
	Name          string              `json:"name"`
	Price         float64             `json:"price"`
	Manufacturer  string              `json:"manufacturer"`
	Vendor        string              `json:"vendor"`
	ProductTypeID *uint64             `json:"product_type_id,omitempty"`
	ProductType   *domain.ProductType `json:"product_type,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

func newProductResponse(product domain.Product) productResponse {
	return productResponse{
		ID:            product.ID,
		Barcode:       product.Barcode,
		Name:          product.Name,
		Price:         product.Price,
		Manufacturer:  product.Manufacturer,
		Vendor:        product.Vendor,
		ProductTypeID: product.ProductTypeID,
		ProductType:   product.ProductType,
		CreatedAt:     product.CreatedAt,
		UpdatedAt:     product.UpdatedAt,
	}
}

// ProductService — операции со справочником комплектующих.
type ProductService interface {
	ListProducts(
		ctx context.Context,
		filter repository.ProductFilter,
	) ([]domain.Product, int64, error)
	GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error)
}

// ProductHandler — HTTP-обработчики комплектующих.
type ProductHandler struct {
	service ProductService
}

// NewProductHandler создаёт обработчик комплектующих.
func NewProductHandler(productService ProductService) *ProductHandler {
	return &ProductHandler{service: productService}
}

// List возвращает комплектующие.
func (h *ProductHandler) List(c *gin.Context) {
	page, pageNumber, limit, ok := parseListPagination(c)
	if !ok {
		return
	}

	products, total, err := h.service.ListProducts(c.Request.Context(), repository.ProductFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Page:   page,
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

package dto

import (
	"time"

	"github.com/luancarvalho/product-api/internal/domain/entity"
)

// ProductResponse DTO para resposta de um produto
type ProductResponse struct {
	ID        string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name      string    `json:"name" example:"Notebook Dell"`
	Price     float64   `json:"price" example:"2500.50"`
	CreatedAt time.Time `json:"createdAt" example:"2026-07-15T10:30:00Z"`
	UpdatedAt time.Time `json:"updatedAt" example:"2026-07-15T10:30:00Z"`
	InStock   bool      `json:"inStock" example:"true"`
}

// NewProductResponse converte uma entidade Product em ProductResponse
func NewProductResponse(product *entity.Product) *ProductResponse {
	return &ProductResponse{
		ID:        product.ID,
		Name:      product.Name,
		Price:     product.Price,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
		InStock:   product.InStock,
	}
}

// NewProductResponseList converte uma lista de Products em ProductResponse
func NewProductResponseList(products []*entity.Product) []ProductResponse {
	responses := make([]ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *NewProductResponse(product)
	}
	return responses
}

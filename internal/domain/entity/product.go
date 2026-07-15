package entity

import "time"

// Product representa a entidade Produto no domínio da aplicação
type Product struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Price         float64   `json:"price"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	InStock       bool      `json:"inStock"`
}

// NewProduct cria uma nova instância de Product
func NewProduct(id, name string, price float64, inStock bool) *Product {
	now := time.Now()
	return &Product{
		ID:        id,
		Name:      name,
		Price:     price,
		CreatedAt: now,
		UpdatedAt: now,
		InStock:   inStock,
	}
}

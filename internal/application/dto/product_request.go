package dto

// CreateProductRequest DTO para criar um novo produto
type CreateProductRequest struct {
	Name    string  `json:"name" binding:"required" example:"Notebook Dell"`
	Price   float64 `json:"price" binding:"required,gt=0" example:"2500.50"`
	InStock bool    `json:"inStock" example:"true"`
}

// UpdateProductRequest DTO para atualizar um produto existente
type UpdateProductRequest struct {
	Name    string  `json:"name" binding:"required" example:"Notebook Dell XPS"`
	Price   float64 `json:"price" binding:"required,gt=0" example:"3000.00"`
	InStock bool    `json:"inStock" example:"false"`
}

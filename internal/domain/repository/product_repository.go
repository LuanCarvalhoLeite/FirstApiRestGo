package repository

import "github.com/luancarvalho/product-api/internal/domain/entity"

// ProductRepository define o contrato para operações de persistência de Produtos
type ProductRepository interface {
	Create(product *entity.Product) error
	GetByID(id string) (*entity.Product, error)
	GetAll() ([]*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id string) error
}

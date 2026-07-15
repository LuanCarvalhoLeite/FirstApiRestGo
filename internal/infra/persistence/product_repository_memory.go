package persistence

import (
	"errors"
	"sync"

	"github.com/luancarvalho/product-api/internal/domain/entity"
	"github.com/luancarvalho/product-api/internal/domain/repository"
)

var ErrProductAlreadyExists = errors.New("produto já existe")

// InMemoryProductRepository implementa ProductRepository usando armazenamento em memória
type InMemoryProductRepository struct {
	products map[string]*entity.Product
	mu       sync.RWMutex
}

// NewInMemoryProductRepository cria uma nova instância do repositório em memória
func NewInMemoryProductRepository() repository.ProductRepository {
	return &InMemoryProductRepository{
		products: make(map[string]*entity.Product),
	}
}

// Create cria um novo produto no repositório
func (r *InMemoryProductRepository) Create(product *entity.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; exists {
		return ErrProductAlreadyExists
	}

	r.products[product.ID] = product
	return nil
}

// GetByID recupera um produto pelo ID
func (r *InMemoryProductRepository) GetByID(id string) (*entity.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.products[id]
	if !exists {
		return nil, nil
	}

	return product, nil
}

// GetAll recupera todos os produtos
func (r *InMemoryProductRepository) GetAll() ([]*entity.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]*entity.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, product)
	}

	return products, nil
}

// Update atualiza um produto existente
func (r *InMemoryProductRepository) Update(product *entity.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[product.ID]; !exists {
		return errors.New("produto não encontrado")
	}

	r.products[product.ID] = product
	return nil
}

// Delete deleta um produto
func (r *InMemoryProductRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.products[id]; !exists {
		return errors.New("produto não encontrado")
	}

	delete(r.products, id)
	return nil
}

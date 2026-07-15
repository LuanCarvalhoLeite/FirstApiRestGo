package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/luancarvalho/product-api/internal/application/dto"
	"github.com/luancarvalho/product-api/internal/domain/entity"
	"github.com/luancarvalho/product-api/internal/domain/repository"
)

var (
	ErrProductNotFound = errors.New("produto não encontrado")
	ErrInvalidPrice    = errors.New("preço deve ser maior que zero")
)

// ProductService encapsula a lógica de negócio relacionada a Produtos
type ProductService struct {
	repo repository.ProductRepository
}

// NewProductService cria uma nova instância de ProductService
func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

// CreateProduct cria um novo produto
func (ps *ProductService) CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
	if req.Price <= 0 {
		return nil, ErrInvalidPrice
	}

	product := entity.NewProduct(
		uuid.New().String(),
		req.Name,
		req.Price,
		req.InStock,
	)

	if err := ps.repo.Create(product); err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product), nil
}

// GetProductByID recupera um produto pelo ID
func (ps *ProductService) GetProductByID(id string) (*dto.ProductResponse, error) {
	product, err := ps.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if product == nil {
		return nil, ErrProductNotFound
	}

	return dto.NewProductResponse(product), nil
}

// ListAllProducts lista todos os produtos
func (ps *ProductService) ListAllProducts() ([]dto.ProductResponse, error) {
	products, err := ps.repo.GetAll()
	if err != nil {
		return nil, err
	}

	return dto.NewProductResponseList(products), nil
}

// UpdateProduct atualiza um produto existente
func (ps *ProductService) UpdateProduct(id string, req *dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	if req.Price <= 0 {
		return nil, ErrInvalidPrice
	}

	product, err := ps.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if product == nil {
		return nil, ErrProductNotFound
	}

	product.Name = req.Name
	product.Price = req.Price
	product.InStock = req.InStock

	if err := ps.repo.Update(product); err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product), nil
}

// DeleteProduct deleta um produto
func (ps *ProductService) DeleteProduct(id string) error {
	product, err := ps.repo.GetByID(id)
	if err != nil {
		return err
	}

	if product == nil {
		return ErrProductNotFound
	}

	return ps.repo.Delete(id)
}

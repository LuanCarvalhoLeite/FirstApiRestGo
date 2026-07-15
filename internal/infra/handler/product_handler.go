package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luancarvalho/product-api/internal/application/dto"
	"github.com/luancarvalho/product-api/internal/application/service"
	"github.com/luancarvalho/product-api/internal/infra/presenter"
)

// ProductHandler encapsula os handlers HTTP para produtos
type ProductHandler struct {
	service *service.ProductService
}

// NewProductHandler cria uma nova instância de ProductHandler
func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// CreateProduct godoc
// @Summary Cria um novo produto
// @Description Cria um novo produto no sistema
// @Tags Produtos
// @Accept json
// @Produce json
// @Param product body dto.CreateProductRequest true "Dados do produto"
// @Success 201 {object} presenter.SuccessResponse{data=dto.ProductResponse}
// @Failure 400 {object} presenter.ErrorResponse
// @Failure 500 {object} presenter.ErrorResponse
// @Router /api/v1/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req dto.CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presenter.SendError(c, http.StatusBadRequest, "Dados inválidos", err.Error())
		return
	}

	result, err := h.service.CreateProduct(&req)
	if err != nil {
		presenter.SendError(c, http.StatusInternalServerError, "Erro ao criar produto", err.Error())
		return
	}

	presenter.SendSuccess(c, http.StatusCreated, "Produto criado com sucesso", result)
}

// GetProductByID godoc
// @Summary Obtém um produto pelo ID
// @Description Recupera os detalhes de um produto específico
// @Tags Produtos
// @Accept json
// @Produce json
// @Param id path string true "ID do produto"
// @Success 200 {object} presenter.SuccessResponse{data=dto.ProductResponse}
// @Failure 404 {object} presenter.ErrorResponse
// @Failure 500 {object} presenter.ErrorResponse
// @Router /api/v1/products/{id} [get]
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.GetProductByID(id)
	if err != nil {
		if err.Error() == service.ErrProductNotFound.Error() {
			presenter.SendError(c, http.StatusNotFound, "Produto não encontrado", "")
			return
		}
		presenter.SendError(c, http.StatusInternalServerError, "Erro ao buscar produto", err.Error())
		return
	}

	presenter.SendSuccess(c, http.StatusOK, "Produto encontrado", result)
}

// ListAllProducts godoc
// @Summary Lista todos os produtos
// @Description Recupera a lista completa de produtos cadastrados
// @Tags Produtos
// @Accept json
// @Produce json
// @Success 200 {object} presenter.SuccessResponse{data=[]dto.ProductResponse}
// @Failure 500 {object} presenter.ErrorResponse
// @Router /api/v1/products [get]
func (h *ProductHandler) ListAllProducts(c *gin.Context) {
	result, err := h.service.ListAllProducts()
	if err != nil {
		presenter.SendError(c, http.StatusInternalServerError, "Erro ao listar produtos", err.Error())
		return
	}

	presenter.SendSuccess(c, http.StatusOK, "Produtos listados com sucesso", result)
}

// UpdateProduct godoc
// @Summary Atualiza um produto
// @Description Atualiza os dados de um produto existente
// @Tags Produtos
// @Accept json
// @Produce json
// @Param id path string true "ID do produto"
// @Param product body dto.UpdateProductRequest true "Novos dados do produto"
// @Success 200 {object} presenter.SuccessResponse{data=dto.ProductResponse}
// @Failure 400 {object} presenter.ErrorResponse
// @Failure 404 {object} presenter.ErrorResponse
// @Failure 500 {object} presenter.ErrorResponse
// @Router /api/v1/products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		presenter.SendError(c, http.StatusBadRequest, "Dados inválidos", err.Error())
		return
	}

	result, err := h.service.UpdateProduct(id, &req)
	if err != nil {
		if err.Error() == service.ErrProductNotFound.Error() {
			presenter.SendError(c, http.StatusNotFound, "Produto não encontrado", "")
			return
		}
		presenter.SendError(c, http.StatusInternalServerError, "Erro ao atualizar produto", err.Error())
		return
	}

	presenter.SendSuccess(c, http.StatusOK, "Produto atualizado com sucesso", result)
}

// DeleteProduct godoc
// @Summary Deleta um produto
// @Description Remove um produto do sistema
// @Tags Produtos
// @Accept json
// @Produce json
// @Param id path string true "ID do produto"
// @Success 204
// @Failure 404 {object} presenter.ErrorResponse
// @Failure 500 {object} presenter.ErrorResponse
// @Router /api/v1/products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	err := h.service.DeleteProduct(id)
	if err != nil {
		if err.Error() == service.ErrProductNotFound.Error() {
			presenter.SendError(c, http.StatusNotFound, "Produto não encontrado", "")
			return
		}
		presenter.SendError(c, http.StatusInternalServerError, "Erro ao deletar produto", err.Error())
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

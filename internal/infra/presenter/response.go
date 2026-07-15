package presenter

import "github.com/gin-gonic/gin"

// SuccessResponse representa uma resposta bem-sucedida
type SuccessResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Operação realizada com sucesso"`
	Data    any    `json:"data"`
}

// ErrorResponse representa uma resposta de erro
type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"Erro ao processar requisição"`
	Error   string `json:"error" example:"detalhes do erro"`
}

// SendSuccess retorna uma resposta de sucesso padronizada
func SendSuccess(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SendError retorna uma resposta de erro padronizada
func SendError(c *gin.Context, statusCode int, message, errMsg string) {
	c.JSON(statusCode, ErrorResponse{
		Success: false,
		Message: message,
		Error:   errMsg,
	})
}

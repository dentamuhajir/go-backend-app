package handler

import (
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
)

type LoanApplicationHandler struct {
	LoanApplicationService *service.LoanApplicationService
}

func NewLoanApplicationHandler(service *service.LoanApplicationService) *LoanApplicationHandler {
	return &LoanApplicationHandler{
		LoanApplicationService: service,
	}
}

func (h *LoanApplicationHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/loan-application", h.LoanApplication)
}

func (h *LoanApplicationHandler) LoanApplication(ctx *gin.Context) {

	ctx.JSON(http.StatusCreated, gin.H{"message": "Loan Application is success stored"})

}

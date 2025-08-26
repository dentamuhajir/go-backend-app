package handler

import (
	"log/slog"
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/request"
	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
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
	r.GET("/loan-application", h.GetLoanApplication)
	r.GET("/loan-application-new", h.GetLoanApplicationNew)
}

func (h *LoanApplicationHandler) LoanApplication(ctx *gin.Context) {
	var req request.LoanApplicationRequest

	userId, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusForbidden, gin.H{
			"message": "User is not exists",
		})
	}

	slog.Info("User ID", "Data", userId)
	// userId := ctx.GetUint("user_id")

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	validate := validator.New()

	if err := validate.Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.LoanApplicationService.CreateLoanApplication(userId, req)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//slog.Info("Loan application request received", "request_data", req)

	ctx.JSON(http.StatusCreated, gin.H{"message": "Loan Application is success stored"})

}

func (h *LoanApplicationHandler) GetLoanApplication(ctx *gin.Context) {
	loans, err := h.LoanApplicationService.GetLoanApplication()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": loans})

}

func (h *LoanApplicationHandler) GetLoanApplicationNew(ctx *gin.Context) {

	loans, err := h.LoanApplicationService.GetLoanApplicationNew()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": loans})

}

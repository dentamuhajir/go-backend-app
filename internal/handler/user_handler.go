package handler

import (
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

type LoginRequest struct {
	Username string
	Password string
}

func NewAuthHandler(s *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: s,
	}
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/user", h.Register)
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	//var user model.User
	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := h.authService.Register(req.Username, req.Password)

	ctx.JSON(http.StatusCreated, gin.H{"message": result})

}

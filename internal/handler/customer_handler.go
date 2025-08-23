package handler

import (
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	CustomerService service.CustomerService
}

func NewCustomerHandler(service *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		CustomerService: *service,
	}
}

func (h *CustomerHandler) RegisterRoutes(ctx *gin.RouterGroup) {
	ctx.GET("/profile", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to protected page",
		})
	})

}
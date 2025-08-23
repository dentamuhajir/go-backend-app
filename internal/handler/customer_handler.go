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

func (h *CustomerHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/profile", func(c *gin.Context) {

		userId, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "User is not exists",
			})
		}

		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Role is not exists",
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to protected page",
			"user_id": userId,
			"role":    role,
		})
	})

}

func (h *CustomerHandler) GetUser(ctx *gin.Context) {
	//
}

func (h *CustomerHandler) UpdateProfile(ctx *gin.Context) {
	//
}

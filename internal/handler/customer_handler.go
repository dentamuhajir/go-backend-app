package handler

import (
	"fmt"
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/request"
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

	r.POST("/profile/update", h.UpdateProfile)

}

func (h *CustomerHandler) GetUser(ctx *gin.Context) {
	//
}

// Define this in service and handler go is detect different so you should refactor in request use one file to use together
//
//	type ProfileResponse struct {
//		UserId        uint
//		FullName      string
//		NIK           string
//		BirthDate     time.Time
//		MartialStatus string
//		Address       string
//		NPWP          string
//	}
func (h *CustomerHandler) UpdateProfile(ctx *gin.Context) {
	userId, _ := ctx.Get("user_id")
	role, _ := ctx.Get("role")

	var req request.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Print(req)
	//return
	err := h.CustomerService.UpdateProfile(userId, role, req)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusAccepted, gin.H{
		"message": "Customer Profile Updated",
	})

	//
}

package handler

import (
	"net/http"

	"github.com/dentamuhajir/go-backend-app/internal/service"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	ArticleService *service.ArticleService
}

func NewArticleHandler(service *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{ArticleService: service}
}

func (h *ArticleHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/article/seed", h.SeedingArticle)
}

func (h *ArticleHandler) SeedingArticle(ctx *gin.Context) {
	if err := h.ArticleService.SeedingArticle(); err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusAccepted, "Article data is seeding sucessfully")

}

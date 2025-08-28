package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type ArticleRepository struct {
	DB *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{DB: db}
}

func (r *ArticleRepository) Create(article *model.Article) error {
	return r.DB.Create(&article).Error
}

func (r *ArticleRepository) CreateInBatch(articles []model.Article, batch int) error {
	return r.DB.CreateInBatches(&articles, batch).Error
}

func (r *ArticleRepository) GetArticles(limit, offset int) ([]model.Article, error) {
	var articles []model.Article
	result := r.DB.Limit(limit).Offset(offset).Find(&articles)
	return articles, result.Error
}

func (r *ArticleRepository) CountArticle() (int64, error) {
	var count int64
	result := r.DB.Model(&model.Article{}).Count(&count)
	return count, result.Error
}

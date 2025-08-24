package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type PropertyRepository struct {
	db *gorm.DB
}

func NewPropertyRepository(db *gorm.DB) *PropertyRepository {
	return &PropertyRepository{ db }
}

func (r *PropertyRepository) Create(property *model.Property) error{
	return r.db.Create(&property).Error
}

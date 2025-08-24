package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type PropertyRepository struct {
	DB *gorm.DB
}

func (r *PropertyRepository) WithTx(tx *gorm.DB) *PropertyRepository {
	return &PropertyRepository{DB: tx}
}

func NewPropertyRepository(db *gorm.DB) *PropertyRepository {
	return &PropertyRepository{db}
}

func (r *PropertyRepository) Create(property *model.Property) error {
	return r.DB.Create(&property).Error
}

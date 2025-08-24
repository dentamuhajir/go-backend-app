package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type EmploymentRepository struct {
	db *gorm.DB
}

func NewEmploymentRepository(db *gorm.DB) *EmploymentRepository {
	return &EmploymentRepository{db}
}

func (r *EmploymentRepository) Create(employment *model.Employement) error {
	return r.db.Create(&employment).Error
}

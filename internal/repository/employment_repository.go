package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type EmploymentRepository struct {
	DB *gorm.DB
}

// Actuallu use NewEmployementRepository is possible as well but WithTx is more readability
func (r *EmploymentRepository) WithTx(tx *gorm.DB) *EmploymentRepository {
	return &EmploymentRepository{DB: tx}
}

func NewEmploymentRepository(db *gorm.DB) *EmploymentRepository {
	return &EmploymentRepository{db}
}

func (r *EmploymentRepository) Create(employment *model.Employement) error {
	return r.DB.Create(&employment).Error
}

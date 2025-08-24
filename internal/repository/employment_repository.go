package repository

import "gorm.io/gorm"

type EmploymentRepository struct {
	db *gorm.DB
}

func NewEmploymentRepository(db *gorm.DB) *EmploymentRepository {
	return &EmploymentRepository{ db }
}


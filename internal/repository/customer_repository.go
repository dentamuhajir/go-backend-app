package repository

import "gorm.io/gorm"

type CustomerRepository struct {
	database *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository{
	return &CustomerRepository{
		database: db,
	}
}


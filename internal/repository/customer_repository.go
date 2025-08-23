package repository

import (
	model "github.com/dentamuhajir/go-backend-app/internal/model/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CustomerRepository struct {
	database *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{
		database: db,
	}
}

func (r *CustomerRepository) Create(customer model.Customer) error {
	//return r.database.Create(&customer).Error

	// Create or Update in GORM
	return r.database.Clauses(clause.OnConflict{
		UpdateAll: true, // All field updated if conflict
	}).Create(&customer).Error
}

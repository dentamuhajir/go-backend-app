package repository

import (
	model "github.com/dentamuhajir/go-backend-app/internal/model/user"
	"gorm.io/gorm"
)

type CustomerRepository struct {
	DB *gorm.DB
}

func (r *CustomerRepository) WithTx(tx *gorm.DB) *CustomerRepository {
	return &CustomerRepository{DB: tx}
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{
		DB: db,
	}
}

func (r *CustomerRepository) Create(customer *model.Customer) error {
	return r.DB.Create(&customer).Error

	// Create or Update in GORM
	// return r.database.Clauses(clause.OnConflict{
	// 	UpdateAll: true, // All field updated if conflict
	// }).Create(&customer).Error
}

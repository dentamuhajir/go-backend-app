package repository

import (
	"log/slog"

	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type LoanApplicationRepository struct {
	DB *gorm.DB
}

func (r *LoanApplicationRepository) WithTx(tx *gorm.DB) *LoanApplicationRepository {
	return &LoanApplicationRepository{DB: tx}
}

func NewLoanApplicationRepository(db *gorm.DB) *LoanApplicationRepository {
	return &LoanApplicationRepository{db}
}

func (r *LoanApplicationRepository) Create(loanApp *model.LoanApplication) error {
	return r.DB.Create(loanApp).Error
}

func (r *LoanApplicationRepository) FindAll() ([]model.LoanApplication, error) {
	var loans []model.LoanApplication

	if err := r.DB.
		Preload("Customer").
		Preload("Employment").
		Preload("Property").
		Preload("Customer.User").
		Preload("Employment.Customer.User").
		Find(&loans).Error; err != nil {
		return nil, err
	}

	slog.Info("loan model", "data", loans)

	return loans, nil
}

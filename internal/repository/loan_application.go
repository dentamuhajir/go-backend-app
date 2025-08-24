package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type LoanApplicationRepository struct {
	db *gorm.DB
}

func NewLoanApplicationRepository(db *gorm.DB) *LoanApplicationRepository {
	return &LoanApplicationRepository{db}
}

func (r *LoanApplicationRepository) Create(loanApp *model.LoanApplication) error {
	return r.db.Create(loanApp).Error
}

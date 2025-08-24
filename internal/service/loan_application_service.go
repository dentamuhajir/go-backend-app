package service

import "github.com/dentamuhajir/go-backend-app/internal/repository"

type LoanApplicationService struct {
	LoanAppRepo *repository.LoanApplicationRepository
}

func NewLoanApplicationService(repo *repository.LoanApplicationRepository) *LoanApplicationService {
	return &LoanApplicationService{
		LoanAppRepo: repo,
	}
}
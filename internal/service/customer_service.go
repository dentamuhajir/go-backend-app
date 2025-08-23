package service

import "github.com/dentamuhajir/go-backend-app/internal/repository"

type CustomerService struct {
	CustomerRepo *repository.CustomerRepository
}

func NewCustomerService(repo *repository.CustomerRepository) *CustomerService {
	return &CustomerService{
		CustomerRepo: repo,
	}
}

package service

import (
	"fmt"

	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/request"
)

type CustomerService struct {
	CustomerRepo *repository.CustomerRepository
}

func NewCustomerService(repo *repository.CustomerRepository) *CustomerService {
	return &CustomerService{
		CustomerRepo: repo,
	}
}

// Define this in service and handler go is detect different so you should refactor in request use one file to use together
// type ProfileResponse struct {
// 	UserId        uint
// 	FullName      string
// 	NIK           string
// 	BirthDate     time.Time
// 	MartialStatus string
// 	Address       string
// 	NPWP          string
// }

func (s *CustomerService) UpdateProfile(req request.UpdateProfileRequest) {
	fmt.Print(req.FullName)
}

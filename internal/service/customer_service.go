package service

import (
	"fmt"

	model "github.com/dentamuhajir/go-backend-app/internal/model/user"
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

func (s *CustomerService) UpdateProfile(userId, role any, req request.UpdateProfileRequest) error {

	id, err := convertAnyToUint(userId)

	if err != nil {
		return err
	}

	// error panic because userId from extract JWT is usually use float64 then convert to uint cause it panic
	//customer.UserId = userId.(uint)

	// var customer model.Customer
	// customer.UserId = id
	// customer.FullName = req.FullName
	// customer.NIK = req.NIK
	// customer.BirthDate = req.BirthDate
	// customer.MartialStatus = req.MartialStatus
	// customer.Address = req.Address
	// customer.NPWP = req.NPWP

	customer := model.Customer{
		UserId:        id,
		FullName:      req.FullName,
		BirthDate:     req.BirthDate,
		MartialStatus: req.MartialStatus,
		Address:       req.Address,
		NPWP:          req.NPWP,
	}

	fmt.Print(customer)

	//return nil

	return s.CustomerRepo.Create(&customer)
}

func convertAnyToUint(val any) (uint, error) {
	switch v := val.(type) {
	case uint:
		return v, nil
	case float64:
		return uint(v), nil
	case int:
		return uint(v), nil
	default:
		return 0, fmt.Errorf("unsupported type for conversion to uint: %T", v)
	}
}

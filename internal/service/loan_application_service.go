package service

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"github.com/dentamuhajir/go-backend-app/internal/model/user"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/request"
)

type LoanApplicationService struct {
	LoanAppRepo    *repository.LoanApplicationRepository
	CustomerRepo   *repository.CustomerRepository
	EmploymentRepo *repository.EmploymentRepository
	PropertyRepo   *repository.PropertyRepository
}

func NewLoanApplicationService(
	loanAppRepo *repository.LoanApplicationRepository,
	customerRepo *repository.CustomerRepository,
	employmentRepo *repository.EmploymentRepository,
	propertyRepo *repository.PropertyRepository,
) *LoanApplicationService {
	return &LoanApplicationService{
		LoanAppRepo:    loanAppRepo,
		CustomerRepo:   customerRepo,
		EmploymentRepo: employmentRepo,
		PropertyRepo:   propertyRepo,
	}
}

func (s *LoanApplicationService) CreateLoanApplication(userId uint, req request.LoanApplicationRequest) error {
	//slog.Info("Loan application request received in service", "request_data", req)
	// if in same package function can use in other package if create redeclare make an error
	//userId, err := convertAnyToUint(userId)

	customer := user.Customer{
		UserId:        userId,
		FullName:      req.Customer.FullName,
		NIK:           req.Customer.NIK,
		BirthDate:     req.Customer.BirthDate,
		MartialStatus: req.Customer.MartialStatus,
		Address:       req.Customer.Address,
		NPWP:          req.Customer.NPWP,
	}

	employment := model.Employement{
		CustomerId:    customer.ID, // before insert we can't got ID customer
		Occupation:    req.Employement.Occupation,
		CompanyName:   req.Employement.CompanyName,
		Position:      req.Employement.Position,
		MonthlyIncome: req.Employement.MonthlyIncome,
	}

	property := model.Property{
		Developer: req.Property.Developer,
		Address:   req.Property.Address,
		Price:     req.Property.Price,
		HouseType: req.Property.HouseType,
	}

	loanApplication := model.LoanApplication{
		CustomerID:    customer.ID,
		EmployementID: employment.ID,
		PropertyID:    property.ID,
		DownPayment:   req.Property.DownPayment,
		LoanAmount:    req.Property.LoanAmount,
		TenorYears:    req.Property.TenorYears,
	}

	if err := s.CustomerRepo.Create(&customer); err != nil {
		return err
	}

	if err := s.EmploymentRepo.Create(&employment); err != nil {
		return err
	}

	if err := s.PropertyRepo.Create(&property); err != nil {
		return err
	}

	if err := s.LoanAppRepo.Create(&loanApplication); err != nil {
		return err
	}

	//slog.Info("Loan Application Model", "data loan", loanApplication)

	return nil

}

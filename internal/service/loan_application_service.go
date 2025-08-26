package service

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/model"
	"github.com/dentamuhajir/go-backend-app/internal/model/user"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/request"
	"github.com/dentamuhajir/go-backend-app/internal/response"
	"gorm.io/gorm"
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

func (s *LoanApplicationService) GetLoanApplication() ([]model.LoanApplication, error) {
	return s.LoanAppRepo.FindAll()
}

func (s *LoanApplicationService) GetLoanApplicationNew() ([]response.LoanApplicationResponse, error) {

	loans, err := s.LoanAppRepo.FindAll()

	if err != nil {
		return nil, err
	}
	// setup array response
	var loansAppResp []response.LoanApplicationResponse
	for _, loan := range loans {
		// Add per item
		response := response.LoanApplicationResponse{
			ID: loan.ID,
			// Status:      loan.Status,
			LoanAmount:  loan.LoanAmount,
			TenorYears:  loan.TenorYears,
			DownPayment: loan.DownPayment,
		}

		if loan.Status == "pending" {
			response.Status = "Waiting for approval"
		} else {
			response.Status = loan.Status
		}

		// nested struct 2
		if loan.Customer.ID != 0 {
			response.Customer.ID = loan.Customer.ID
			response.Customer.FullName = loan.Customer.FullName

			if loan.Customer.User.ID != 0 {
				response.Customer.User.Email = loan.Customer.User.Email
			}
		}
		// append
		loansAppResp = append(loansAppResp, response)
	}

	return loansAppResp, nil
}

func (s *LoanApplicationService) CreateLoanApplication(userId any, req request.LoanApplicationRequest) error {
	//slog.Info("User ID from JWT auth", "request_data", userId)
	//slog.Info("Loan application request received in service", "request_data", req)
	userID, _ := convertAnyToUint(userId)
	// if in same package function can use in other package if create redeclare make an error
	//userId, err := convertAnyToUint(userId)

	birthDate, err := time.Parse("2006-01-02", req.Customer.BirthDate)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	// employment := model.Employement{
	// 	//CustomerId:    customer.ID, // before insert we can't got ID customer
	// 	Occupation:    req.Employment.Occupation,
	// 	CompanyName:   req.Employment.CompanyName,
	// 	Position:      req.Employment.Position,
	// 	MonthlyIncome: req.Employment.MonthlyIncome,
	// }

	// property := model.Property{
	// 	Developer: req.Property.Developer,
	// 	Address:   req.Property.Address,
	// 	Price:     req.Property.Price,
	// 	HouseType: req.Property.HouseType,
	// }

	// slog.Info("Employment ", "data", employment)
	// slog.Info("Property ", "data", property)

	// customer := user.Customer{
	// 	UserId:        userID,
	// 	FullName:      req.Customer.FullName,
	// 	NIK:           req.Customer.NIK,
	// 	BirthDate:     birthDate,
	// 	MaritalStatus: req.Customer.MartialStatus,
	// 	Address:       req.Customer.Address,
	// 	NPWP:          req.Customer.NPWP,
	// }
	// // s.CustomerRepo.Create(&customer)
	// slog.Info("Customer ", "data", customer)

	// return nil
	return s.LoanAppRepo.DB.Transaction(func(tx *gorm.DB) error {
		customer := user.Customer{
			UserId:        userID,
			FullName:      req.Customer.FullName,
			NIK:           req.Customer.NIK,
			BirthDate:     birthDate,
			MaritalStatus: req.Customer.MartialStatus,
			Address:       req.Customer.Address,
			NPWP:          req.Customer.NPWP,
		}

		if err := s.CustomerRepo.WithTx(tx).Create(&customer); err != nil {
			return err
		}

		slog.Info("Pass here customer I d ========================", "data", customer.ID)

		employment := model.Employment{
			CustomerId:    customer.ID, // before insert we can't got ID customer
			Occupation:    req.Employment.Occupation,
			CompanyName:   req.Employment.CompanyName,
			Position:      req.Employment.Position,
			MonthlyIncome: req.Employment.MonthlyIncome,
		}

		if err := s.EmploymentRepo.WithTx(tx).Create(&employment); err != nil {
			return err
		}

		property := model.Property{
			Developer: req.Property.Developer,
			Address:   req.Property.Address,
			Price:     req.Property.Price,
			HouseType: req.Property.HouseType,
		}

		if err := s.PropertyRepo.WithTx(tx).Create(&property); err != nil {
			return err
		}

		loanApplication := model.LoanApplication{
			CustomerID:   customer.ID,
			EmploymentID: employment.ID,
			PropertyID:   property.ID,
			DownPayment:  req.Property.DownPayment,
			LoanAmount:   req.Property.LoanAmount,
			TenorYears:   req.Property.TenorYears,
		}

		if err := s.LoanAppRepo.WithTx(tx).Create(&loanApplication); err != nil {
			return err
		}

		return nil

	})

}

// if use direct gorm.DB not using All Repository
// err := s.DB.Transaction(func(tx *gorm.DB) error {
// 		// 1. Customer
// 		customer := user.Customer{
// 			UserId:        userId,
// 			FullName:      req.Customer.FullName,
// 			NIK:           req.Customer.NIK,
// 			BirthDate:     req.Customer.BirthDate,
// 			MartialStatus: req.Customer.MartialStatus,
// 			Address:       req.Customer.Address,
// 			NPWP:          req.Customer.NPWP,
// 		}
// 		if err := tx.Create(&customer).Error; err != nil {
// 			return err
// 		}

// 		// 2. Employment
// 		employment := model.Employement{
// 			CustomerId:    customer.ID,
// 			Occupation:    req.Employement.Occupation,
// 			CompanyName:   req.Employement.CompanyName,
// 			Position:      req.Employement.Position,
// 			MonthlyIncome: req.Employement.MonthlyIncome,
// 		}
// 		if err := tx.Create(&employment).Error; err != nil {
// 			return err
// 		}

// 		// 3. Property
// 		property := model.Property{
// 			Developer: req.Property.Developer,
// 			Address:   req.Property.Address,
// 			Price:     req.Property.Price,
// 			HouseType: req.Property.HouseType,
// 		}
// 		if err := tx.Create(&property).Error; err != nil {
// 			return err
// 		}

// 		// 4. Loan Application
// 		loan = model.LoanApplication{
// 			CustomerID:    customer.ID,
// 			EmployementID: employment.ID,
// 			PropertyID:    property.ID,
// 			DownPayment:   req.Property.DownPayment,
// 			LoanAmount:    req.Property.LoanAmount,
// 			TenorYears:    req.Property.TenorYears,
// 			Status:        "pending",
// 		}
// 		if err := tx.Create(&loan).Error; err != nil {
// 			return err
// 		}

// 		return nil
// 	})

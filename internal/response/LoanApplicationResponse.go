package response

import "time"

// LoanApplicationResponse is the DTO for the main loan application data.
type LoanApplicationResponse struct {
	ID          uint               `json:"id"`
	Status      string             `json:"status"`
	LoanAmount  float64            `json:"loan_amount"`
	TenorYears  int                `json:"tenor_years"`
	DownPayment float64            `json:"down_payment"`
	CreatedAt   time.Time          `json:"created_at"`
	Customer    CustomerResponse   `json:"customer_info"`
	Employment  EmploymentResponse `json:"employment_details"`
	Property    PropertyResponse   `json:"property_details"`
}

// CustomerResponse contains relevant customer information.
type CustomerResponse struct {
	ID            uint         `json:"id"`
	FullName      string       `json:"full_name"`
	NIK           string       `json:"nik"`
	MaritalStatus string       `json:"marital_status"`
	Address       string       `json:"address"`
	User          UserResponse `json:"user_account"`
}

// UserResponse contains only safe user data.
type UserResponse struct {
	ID          uint   `json:"id"`
	Email       string `json:"email"`
	PhoneNumber uint   `json:"phone_number"`
	Role        string `json:"role"`
}

// EmploymentResponse contains employment details.
type EmploymentResponse struct {
	ID            uint    `json:"id"`
	Occupation    string  `json:"occupation"`
	CompanyName   string  `json:"company_name"`
	Position      string  `json:"position"`
	MonthlyIncome float64 `json:"monthly_income"`
}

// PropertyResponse contains property details.
type PropertyResponse struct {
	ID        uint    `json:"id"`
	Developer string  `json:"developer"`
	Address   string  `json:"address"`
	Price     float64 `json:"price"`
	HouseType string  `json:"house_type"`
}

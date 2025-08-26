package request

type LoanApplicationRequest struct {
	Customer   Customer
	Employment Employment
	Property   Property
}

type Customer struct {
	FullName      string `json:"full_name" validate:"required"`
	NIK           string `json:"nik" validate:"required"`
	BirthDate     string `json:"birth_date" validate:"required"`
	MartialStatus string `json:"marital_status" validate:"required"`
	Address       string `json:"address" validate:"required"`
	NPWP          string `json:"npwp" validate:"required"`
}

// type Employement struct {
// 	Occupation    string  `json:"occupation" validate:"required"`
// 	CompanyName   string  `json:"company_name" validate:"required"`
// 	Position      string  `json:"position" validate:"required"`
// 	MonthlyIncome float64 `json:"monthly_income" validate:"required"`
// }

type Employment struct {
	Occupation    string  `json:"occupation" validate:"required"`
	CompanyName   string  `json:"company_name" validate:"required"`
	Position      string  `json:"position" validate:"required"`
	MonthlyIncome float64 `json:"monthly_income" validate:"required"`
}

type Property struct {
	Developer   string  `json:"developer" validate:"required"`
	Address     string  `json:"address" validate:"required"`
	Price       float64 `json:"price" validate:"required"`
	HouseType   string  `json:"house_type" validate:"required"`
	DownPayment float64 `json:"down_payment" validate:"required"`
	LoanAmount  float64 `json:"loan_amount" validate:"required"`
	TenorYears  int     `json:"tenor_years" validate:"required"`
}

// Body Request
// {
//   "customer": {
//     "full_name": "Budi Santoso",
//     "nik": "3276010101010001",
//     "birth_date": "1995-01-01",
//     "marital_status": "Menikah",
//     "phone": "08123456789",
//     "email": "budi@mail.com",
//     "address_domisili": "Jl. Melati No. 1",
//     "address_ktp": "Jl. Mawar No. 2",
//     "npwp": "09.123.456.7-890.000"
//   },
//   "employment": {
//     "occupation": "Karyawan",
//     "company_name": "PT Maju Jaya",
//     "position": "Staff IT",
//     "years_of_service": 3,
//     "monthly_income": 12000000,
//   },
//   "property": {
//     "developer": "PT Properti Sejahtera",
//     "address": "Cluster Harmoni, Jakarta",
//     "price": 500000000,
//     "down_payment": 100000000,
//     "loan_amount": 400000000,
//     "tenor_years": 15,
//     "house_type": "non-subsidi"
//   }
// }

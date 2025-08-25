package request

type LoanApplicationRequest struct {
	Customer    Customer
	Employement Employement
	Property    Property
}

type Customer struct {
	FullName      string `json:"full_name" validate:"required"`
	NIK           string `json:"nik" validate:"required"`
	BirthDate     string `json:"birth_date" validate:"required"`
	MartialStatus string `json:"marital_status" validate:"required"`
	Address       string `json:"address" validate:"required"`
	NPWP          string `json:"npwp" validate:"required"`
}

type Employement struct {
	Occupation    string
	CompanyName   string
	Position      string
	MonthlyIncome float64
}

type Property struct {
	Developer   string
	Address     string
	Price       float64
	HouseType   string
	DownPayment float64
	LoanAmount  float64
	TenorYears  int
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

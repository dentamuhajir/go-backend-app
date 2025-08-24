package model

type Employement struct {
	ID            uint `gorm:"primaryKey"`
	CustomerId    uint `gorm:"not null"`
	Occupation    string
	CompanyName   string
	Position      string
	MonthlyIncome float64
}

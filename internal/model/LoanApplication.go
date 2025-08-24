package model

import "time"

type LoanApplication struct {
	ID           uint `gorm:"primaryKey"`
	CustomerID   uint
	EmployemenID uint
	PropertyID   uint
	DownPayment  float64
	LoanAmount   float64
	TenorYears   int
	Status       string `gorm:"default:'pending'"` // pending, approved, rejected
	CreatedAt    time.Time
}

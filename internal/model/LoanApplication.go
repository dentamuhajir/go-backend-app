package model

import (
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/model/user"
)

type LoanApplication struct {
	ID           uint `gorm:"primaryKey"`
	CustomerID   uint
	EmploymentID uint
	PropertyID   uint
	DownPayment  float64
	LoanAmount   float64
	TenorYears   int
	Status       string `gorm:"default:'pending'"` // pending, approved, rejected
	CreatedAt    time.Time
	Customer     user.Customer
	Employment   Employment
	Property     Property
}

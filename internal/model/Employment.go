package model

import (
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/model/user"
)

type Employement struct {
	ID            uint `gorm:"primaryKey"`
	CustomerId    uint `gorm:"not null"`
	Occupation    string
	CompanyName   string
	Position      string
	MonthlyIncome float64
	Customer      user.Customer
	CreatedAt     time.Time
}

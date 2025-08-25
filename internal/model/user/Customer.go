package user

import (
	"time"
)

type Customer struct {
	ID            uint   `gorm:"primaryKey"`
	UserId        uint   `gorm:"not null"`
	FullName      string `gorm:"not null"`
	NIK           string `gorm:"unique;not null"`
	BirthDate     time.Time
	MaritalStatus string
	Address       string
	NPWP          string
	// Customer and User in same package so to call just use User do not import
	User      User
	CreatedAt time.Time
	UpdatedAt time.Time
}

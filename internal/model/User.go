package model

import "time"

type User struct {
	ID          uint   `gorm:"primaryKey"`
	FullName    string `gorm:"not null"`
	Email       string `gorm:"unique; not null"`
	PhoneNumber uint   `gorm:"unique; not null"`
	Password    string `gorm:"not null"`     // hashed
	Role        string `gorm:"default:user"` // e.g. user, admin, loan_officer
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

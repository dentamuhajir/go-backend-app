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
	// This is the key fix. It tells GORM to use UserId as the foreign key.
	// Or using UserID i think is automatically but i don't know
	User User `gorm:"foreignKey:UserId"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

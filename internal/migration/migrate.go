package migration

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	modelUser "github.com/dentamuhajir/go-backend-app/internal/model/user"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) string {

	err := db.AutoMigrate(
		&modelUser.User{},
		&modelUser.Customer{},
		&model.Employement{},
		&model.Property{},
		&model.LoanApplication{},
	)
	if err != nil {
		return err.Error()
	}

	return "Migrations successfully"
}

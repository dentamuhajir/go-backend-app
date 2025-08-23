package migration

import (
	model "github.com/dentamuhajir/go-backend-app/internal/model/user"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) string {

	err := db.AutoMigrate(
		&model.User{},
		&model.Customer{},
	)
	if err != nil {
		return err.Error()
	}

	return "Migrations successfully"
}

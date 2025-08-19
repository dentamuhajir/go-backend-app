package migration

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) string {

	err := db.AutoMigrate(&model.User{})
	if err != nil {
		return err.Error()
	}

	return "Migrations successfully"
}

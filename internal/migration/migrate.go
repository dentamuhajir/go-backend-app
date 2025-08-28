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
		&model.Employment{},
		&model.Property{},
		&model.LoanApplication{},
		&model.Article{},
	)
	if err != nil {
		return err.Error()
	}

	return "Migrations successfully"
}

func DropTables(db *gorm.DB) string {
	err := db.Migrator().DropTable(
		&model.LoanApplication{},
		&modelUser.Customer{},
		&model.Employment{},
		&model.Property{},
	)

	if err != nil {
		return err.Error()
	}

	return "Successfully drop table"
}

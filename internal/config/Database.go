package config

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	Host     string
	User     string
	Password string
	DBname   string
	Port     int
	Sslmode  string
}

// Wrong approach
// func (db *Database) NewDatabase() *Database {
func NewDatabase() *Database {
	return &Database{
		Host:     "localhost",
		User:     "postgres",
		Password: "Zcbsdbsdgwegwet23",
		DBname:   "finance_app",
		Port:     5432,
		Sslmode:  "disable",
	}
}

func (db *Database) Connect() (*gorm.DB, error) {

	// Wrong Approach
	// cfg := Database{
	// 	"localhost",
	// 	"postgres",
	// 	"Zcbsdbsdgwegwet23",
	// 	"finance_app",
	// 	5432,
	// 	"disable",
	// }

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s", db.Host, db.User, db.Password, db.DBname, db.Port, db.Sslmode)

	//fmt.Print(dsn)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}
	return database, err
}

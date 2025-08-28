package model

import "time"

type Article struct {
	ID       uint `gorm:"primaryKey"`
	Title    string
	Content  string
	Image    string
	CreateAt time.Time
}

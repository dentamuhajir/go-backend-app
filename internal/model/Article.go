package model

import "time"

type Article struct {
	ID       uint
	Title    string
	Content  string
	Image    string
	CreateAt time.Time
}

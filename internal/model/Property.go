package model

type Property struct {
	ID        uint `gorm:"primaryKey"`
	Developer string
	Address   string
	Price     float64
	HouseType string // subsidi / non-subsidi
}

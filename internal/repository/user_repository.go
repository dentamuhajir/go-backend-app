package repository

import (
	"github.com/dentamuhajir/go-backend-app/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db}
}

func (r *UserRepository) Create1(user model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) Create2(user *model.User) error {
	return r.db.Create(user).Error
}

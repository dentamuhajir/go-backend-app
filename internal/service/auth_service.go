package service

import (
	"github.com/dentamuhajir/go-backend-app/internal/repository"
)

type AuthService struct {
	r *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{r: repo}
}

func (s *AuthService) Register(username string, password string) string {
	// do an action
	return "username: " + username + " password: " + password
}

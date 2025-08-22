package service

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/model"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: repo}
}

func (s *AuthService) Register(fullName, email string, phoneNumber uint, password, role string) error {
	// do an action
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &model.User{
		FullName:    fullName,
		Email:       email,
		PhoneNumber: phoneNumber,
		Password:    string(passwordHash),
		Role:        role,
	}

	return s.userRepo.Create(user)
}

func (s *AuthService) ValidateToken(tokenString string) (*jwt.MapClaims, error) {
	// Must be refactor in jwt config
	jwtSecret := os.Getenv("JWT_SECRET")

	// Parse and validate a JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Ensure the token is signed with HMAC (HS256, HS384, HS512)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}

		// Return the secret key used to verify the signature
		// (must be the same one used when generating the token)
		return []byte(jwtSecret), nil
	})

	// If parsing failed or the token is invalid, return error
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Extract claims (payload data inside the JWT)
	// jwt.MapClaims is basically map[string]interface{}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	// Return claims so caller can access them (e.g. user_id, email, exp)
	return &claims, nil

}

func (s *AuthService) Login(email string, password string) (string, error) {

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid credentils")
	}

	// Must be refactor in jwt config
	jwtExpirationHour, _ := strconv.Atoi(os.Getenv("JWT_EXPIRATION_HOURS"))
	jwtSecret := os.Getenv("JWT_SECRET")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * time.Duration(jwtExpirationHour)).Unix(),
	})

	tokenString, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", err
	}

	return tokenString, nil

}

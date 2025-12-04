package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/infra/postgres"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

func NewAuthService() usecase.AuthUsecase {
	return &AuthService{}
}

func (s *AuthService) Register(email, password string) (*entity.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return nil, err
	}

	user := entity.User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := postgres.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	var user entity.User
	postgres.DB.Where("email = ?", email).First(&user)

	if user.ID == 0 {
		return "", errors.New("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("incorrect password")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	t, err := token.SignedString([]byte("secret")) // TODO: Move secret to env
	if err != nil {
		return "", err
	}

	return t, nil
}

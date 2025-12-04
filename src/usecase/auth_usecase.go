package usecase

import "github.com/kimimarokaguya/lightkid-api/src/entity"

type AuthUsecase interface {
	Register(email, password string) (*entity.User, error)
	Login(email, password string) (string, error)
}

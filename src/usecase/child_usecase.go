package usecase

import "github.com/kimimarokaguya/lightkid-api/src/entity"

type ChildUsecase interface {
	GetChildren(userID uint) ([]entity.Child, error)
	CreateChild(userID uint, child *entity.Child) (*entity.Child, error)
	UpdateChild(userID uint, childID uint, child *entity.Child) (*entity.Child, error)
	DeleteChild(userID uint, childID uint) error
}

package service

import (
	"errors"

	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/infra/postgres"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type ChildService struct{}

func NewChildService() usecase.ChildUsecase {
	return &ChildService{}
}

func (s *ChildService) GetChildren(userID uint) ([]entity.Child, error) {
	var children []entity.Child
	if err := postgres.DB.Where("user_id = ?", userID).Find(&children).Error; err != nil {
		return nil, err
	}
	return children, nil
}

func (s *ChildService) CreateChild(userID uint, child *entity.Child) (*entity.Child, error) {
	child.UserID = userID
	if err := postgres.DB.Create(child).Error; err != nil {
		return nil, err
	}
	return child, nil
}

func (s *ChildService) UpdateChild(userID uint, childID uint, child *entity.Child) (*entity.Child, error) {
	var existingChild entity.Child
	if err := postgres.DB.Where("id = ? AND user_id = ?", childID, userID).First(&existingChild).Error; err != nil {
		return nil, errors.New("child not found")
	}

	// Update fields
	existingChild.Name = child.Name
	existingChild.Nickname = child.Nickname
	existingChild.BirthDate = child.BirthDate
	existingChild.Gender = child.Gender
	existingChild.ThemeColor = child.ThemeColor
	existingChild.BirthWeight = child.BirthWeight
	existingChild.BirthHeight = child.BirthHeight
	existingChild.Notes = child.Notes

	if err := postgres.DB.Save(&existingChild).Error; err != nil {
		return nil, err
	}

	return &existingChild, nil
}

func (s *ChildService) DeleteChild(userID uint, childID uint) error {
	var child entity.Child
	if err := postgres.DB.Where("id = ? AND user_id = ?", childID, userID).First(&child).Error; err != nil {
		return errors.New("child not found")
	}

	if err := postgres.DB.Delete(&child).Error; err != nil {
		return err
	}

	return nil
}

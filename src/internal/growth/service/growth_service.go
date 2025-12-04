package service

import (
	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/infra/postgres"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type GrowthService struct{}

func NewGrowthService() usecase.GrowthUsecase {
	return &GrowthService{}
}

func (s *GrowthService) GetGrowthStandards(gender string) ([]entity.GrowthStandard, error) {
	var standards []entity.GrowthStandard
	query := postgres.DB
	if gender != "" {
		query = query.Where("gender = ?", gender)
	}
	if err := query.Find(&standards).Error; err != nil {
		return nil, err
	}
	return standards, nil
}

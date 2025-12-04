package usecase

import "github.com/kimimarokaguya/lightkid-api/src/entity"

type GrowthUsecase interface {
	GetGrowthStandards(gender string) ([]entity.GrowthStandard, error)
}

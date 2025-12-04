package usecase

import "github.com/suthep/lightkid-api/src/entity"

type GrowthUsecase interface {
	GetGrowthStandards(gender string) ([]entity.GrowthStandard, error)
}

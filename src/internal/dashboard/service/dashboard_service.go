package service

import (
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type DashboardService struct{}

func NewDashboardService() usecase.DashboardUsecase {
	return &DashboardService{}
}

func (s *DashboardService) GetDashboardData(childID uint) (map[string]interface{}, error) {
	// Mock implementation for MVP
	return map[string]interface{}{
		"child_id": childID,
		"summary":  "Dashboard data",
	}, nil
}

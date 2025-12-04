package service

import (
	"github.com/suthep/lightkid-api/src/usecase"
)

type ReportService struct{}

func NewReportService() usecase.ReportUsecase {
	return &ReportService{}
}

func (s *ReportService) GetReport(childID uint, period string) (map[string]interface{}, error) {
	// Mock implementation for MVP
	return map[string]interface{}{
		"child_id": childID,
		"period":   period,
		"summary":  "Report data",
	}, nil
}

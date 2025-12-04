package usecase

type ReportUsecase interface {
	GetReport(childID uint, period string) (map[string]interface{}, error)
}

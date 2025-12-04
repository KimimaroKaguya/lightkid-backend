package usecase

type DashboardUsecase interface {
	GetDashboardData(childID uint) (map[string]interface{}, error)
}

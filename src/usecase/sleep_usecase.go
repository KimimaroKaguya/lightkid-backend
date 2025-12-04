package usecase

type SleepUsecase interface {
	GetSleepAnalysis(childID uint) (map[string]interface{}, error)
}

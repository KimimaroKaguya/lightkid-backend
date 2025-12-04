package usecase

import "github.com/kimimarokaguya/lightkid-api/src/entity"

type ActivityUsecase interface {
	GetTrackers(userID uint) ([]entity.Tracker, error)
	CreateTracker(userID uint, tracker *entity.Tracker) (*entity.Tracker, error)
	DeleteTracker(userID uint, trackerID uint) error
	GetLogs(childID uint) ([]entity.Log, error)
	CreateLog(log *entity.Log) (*entity.Log, error)
}

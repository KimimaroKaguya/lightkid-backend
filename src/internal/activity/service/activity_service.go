package service

import (
	"errors"

	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/infra/postgres"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type ActivityService struct{}

func NewActivityService() usecase.ActivityUsecase {
	return &ActivityService{}
}

func (s *ActivityService) GetTrackers(userID uint) ([]entity.Tracker, error) {
	var trackers []entity.Tracker
	if err := postgres.DB.Where("user_id = ?", userID).Find(&trackers).Error; err != nil {
		return nil, err
	}
	return trackers, nil
}

func (s *ActivityService) CreateTracker(userID uint, tracker *entity.Tracker) (*entity.Tracker, error) {
	tracker.UserID = userID
	if err := postgres.DB.Create(tracker).Error; err != nil {
		return nil, err
	}
	return tracker, nil
}

func (s *ActivityService) DeleteTracker(userID uint, trackerID uint) error {
	var tracker entity.Tracker
	if err := postgres.DB.Where("id = ? AND user_id = ?", trackerID, userID).First(&tracker).Error; err != nil {
		return errors.New("tracker not found")
	}

	if err := postgres.DB.Delete(&tracker).Error; err != nil {
		return err
	}
	return nil
}

func (s *ActivityService) GetLogs(childID uint) ([]entity.Log, error) {
	var logs []entity.Log
	if err := postgres.DB.Where("child_id = ?", childID).Order("logged_at desc").Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (s *ActivityService) CreateLog(log *entity.Log) (*entity.Log, error) {
	// Calculate base value (simple logic for MVP)
	if log.Unit == "oz" {
		log.BaseValue = log.Value * 29.5735 // oz to ml
	} else {
		log.BaseValue = log.Value
	}

	if err := postgres.DB.Create(log).Error; err != nil {
		return nil, err
	}
	return log, nil
}

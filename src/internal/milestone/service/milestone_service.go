package service

import (
	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/infra/postgres"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type MilestoneService struct{}

func NewMilestoneService() usecase.MilestoneUsecase {
	return &MilestoneService{}
}

func (s *MilestoneService) GetMilestones() ([]entity.Milestone, error) {
	var milestones []entity.Milestone
	if err := postgres.DB.Find(&milestones).Error; err != nil {
		return nil, err
	}
	return milestones, nil
}

func (s *MilestoneService) GetUserMilestones(childID uint) ([]entity.UserMilestone, error) {
	var userMilestones []entity.UserMilestone
	if err := postgres.DB.Where("child_id = ?", childID).Find(&userMilestones).Error; err != nil {
		return nil, err
	}
	return userMilestones, nil
}

func (s *MilestoneService) UpdateUserMilestone(userMilestone *entity.UserMilestone) (*entity.UserMilestone, error) {
	var existing entity.UserMilestone
	err := postgres.DB.Where("child_id = ? AND milestone_id = ?", userMilestone.ChildID, userMilestone.MilestoneID).First(&existing).Error

	if err == nil {
		// Update existing
		existing.AchievedAt = userMilestone.AchievedAt
		existing.Notes = userMilestone.Notes
		if err := postgres.DB.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}

	// Create new
	if err := postgres.DB.Create(userMilestone).Error; err != nil {
		return nil, err
	}
	return userMilestone, nil
}

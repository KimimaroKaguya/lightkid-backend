package usecase

import "github.com/kimimarokaguya/lightkid-api/src/entity"

type MilestoneUsecase interface {
	GetMilestones() ([]entity.Milestone, error)
	GetUserMilestones(childID uint) ([]entity.UserMilestone, error)
	UpdateUserMilestone(userMilestone *entity.UserMilestone) (*entity.UserMilestone, error)
}

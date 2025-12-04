package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type MilestoneHandler struct {
	milestoneUseCase usecase.MilestoneUsecase
}

func NewMilestoneHandler(milestoneUseCase usecase.MilestoneUsecase) *MilestoneHandler {
	return &MilestoneHandler{milestoneUseCase: milestoneUseCase}
}

func (h *MilestoneHandler) GetMilestones(c *fiber.Ctx) error {
	milestones, err := h.milestoneUseCase.GetMilestones()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(milestones)
}

func (h *MilestoneHandler) GetUserMilestones(c *fiber.Ctx) error {
	childID := c.QueryInt("child_id")
	userMilestones, err := h.milestoneUseCase.GetUserMilestones(uint(childID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(userMilestones)
}

func (h *MilestoneHandler) UpdateUserMilestone(c *fiber.Ctx) error {
	var userMilestone entity.UserMilestone
	if err := c.BodyParser(&userMilestone); err != nil {
		return err
	}

	updated, err := h.milestoneUseCase.UpdateUserMilestone(&userMilestone)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.JSON(updated)
}

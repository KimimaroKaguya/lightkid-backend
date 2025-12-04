package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type SleepHandler struct {
	sleepUseCase usecase.SleepUsecase
}

func NewSleepHandler(sleepUseCase usecase.SleepUsecase) *SleepHandler {
	return &SleepHandler{sleepUseCase: sleepUseCase}
}

func (h *SleepHandler) GetSleepAnalysis(c *fiber.Ctx) error {
	childID := c.QueryInt("child_id")
	data, err := h.sleepUseCase.GetSleepAnalysis(uint(childID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(data)
}

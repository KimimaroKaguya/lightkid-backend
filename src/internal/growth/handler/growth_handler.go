package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type GrowthHandler struct {
	growthUseCase usecase.GrowthUsecase
}

func NewGrowthHandler(growthUseCase usecase.GrowthUsecase) *GrowthHandler {
	return &GrowthHandler{growthUseCase: growthUseCase}
}

func (h *GrowthHandler) GetGrowthStandards(c *fiber.Ctx) error {
	gender := c.Query("gender")
	standards, err := h.growthUseCase.GetGrowthStandards(gender)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(standards)
}

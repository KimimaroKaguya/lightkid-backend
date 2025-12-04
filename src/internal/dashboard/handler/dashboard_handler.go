package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type DashboardHandler struct {
	dashboardUseCase usecase.DashboardUsecase
}

func NewDashboardHandler(dashboardUseCase usecase.DashboardUsecase) *DashboardHandler {
	return &DashboardHandler{dashboardUseCase: dashboardUseCase}
}

func (h *DashboardHandler) GetDashboard(c *fiber.Ctx) error {
	childID := c.QueryInt("child_id")
	data, err := h.dashboardUseCase.GetDashboardData(uint(childID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(data)
}

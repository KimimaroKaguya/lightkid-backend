package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type ReportHandler struct {
	reportUseCase usecase.ReportUsecase
}

func NewReportHandler(reportUseCase usecase.ReportUsecase) *ReportHandler {
	return &ReportHandler{reportUseCase: reportUseCase}
}

func (h *ReportHandler) GetReport(c *fiber.Ctx) error {
	childID := c.QueryInt("child_id")
	period := c.Query("period")
	data, err := h.reportUseCase.GetReport(uint(childID), period)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(data)
}

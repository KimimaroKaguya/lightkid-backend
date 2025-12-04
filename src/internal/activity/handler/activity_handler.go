package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type ActivityHandler struct {
	activityUseCase usecase.ActivityUsecase
}

func NewActivityHandler(activityUseCase usecase.ActivityUsecase) *ActivityHandler {
	return &ActivityHandler{activityUseCase: activityUseCase}
}

func (h *ActivityHandler) GetTrackers(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	trackers, err := h.activityUseCase.GetTrackers(uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(trackers)
}

func (h *ActivityHandler) CreateTracker(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	var tracker entity.Tracker

	if err := c.BodyParser(&tracker); err != nil {
		return err
	}

	createdTracker, err := h.activityUseCase.CreateTracker(uint(userID), &tracker)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Could not create tracker",
			"error":   err.Error(),
		})
	}

	return c.JSON(createdTracker)
}

func (h *ActivityHandler) DeleteTracker(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	userID := c.Locals("user_id").(float64)

	if err := h.activityUseCase.DeleteTracker(uint(userID), uint(id)); err != nil {
		status := fiber.StatusInternalServerError
		if err.Error() == "tracker not found" {
			status = fiber.StatusNotFound
		}
		return c.Status(status).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Tracker deleted successfully",
	})
}

func (h *ActivityHandler) GetLogs(c *fiber.Ctx) error {
	childID := c.QueryInt("child_id")
	if childID == 0 {
		return c.JSON([]entity.Log{})
	}

	logs, err := h.activityUseCase.GetLogs(uint(childID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(logs)
}

func (h *ActivityHandler) CreateLog(c *fiber.Ctx) error {
	var logEntry entity.Log
	if err := c.BodyParser(&logEntry); err != nil {
		return err
	}

	createdLog, err := h.activityUseCase.CreateLog(&logEntry)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Could not create log",
			"error":   err.Error(),
		})
	}

	return c.JSON(createdLog)
}

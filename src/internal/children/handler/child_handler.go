package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"github.com/kimimarokaguya/lightkid-api/src/usecase"
)

type ChildHandler struct {
	childUseCase usecase.ChildUsecase
}

func NewChildHandler(childUseCase usecase.ChildUsecase) *ChildHandler {
	return &ChildHandler{childUseCase: childUseCase}
}

func (h *ChildHandler) GetChildren(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	children, err := h.childUseCase.GetChildren(uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.JSON(children)
}

func (h *ChildHandler) CreateChild(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	var child entity.Child

	if err := c.BodyParser(&child); err != nil {
		return err
	}

	createdChild, err := h.childUseCase.CreateChild(uint(userID), &child)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Could not create child",
			"error":   err.Error(),
		})
	}

	return c.JSON(createdChild)
}

func (h *ChildHandler) UpdateChild(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	userID := c.Locals("user_id").(float64)
	var child entity.Child

	if err := c.BodyParser(&child); err != nil {
		return err
	}

	updatedChild, err := h.childUseCase.UpdateChild(uint(userID), uint(id), &child)
	if err != nil {
		status := fiber.StatusInternalServerError
		if err.Error() == "child not found" {
			status = fiber.StatusNotFound
		}
		return c.Status(status).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.JSON(updatedChild)
}

func (h *ChildHandler) DeleteChild(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	userID := c.Locals("user_id").(float64)

	if err := h.childUseCase.DeleteChild(uint(userID), uint(id)); err != nil {
		status := fiber.StatusInternalServerError
		if err.Error() == "child not found" {
			status = fiber.StatusNotFound
		}
		return c.Status(status).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Child deleted successfully",
	})
}

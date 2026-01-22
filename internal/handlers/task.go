package handlers

import (
	"task-manager/internal/database"
	"task-manager/internal/models"

	"github.com/gofiber/fiber/v2"
)

// @Summary Get all tasks
// @Tags tasks
// @Param status query string false "Filter by status"
// @Success 200 {array} models.Task
// @Router /tasks [get]
func GetTasks(c *fiber.Ctx) error {
	var tasks []models.Task
	db := database.DB
	status := c.Query("status")
	if status != "" {
		db = db.Where("status = ?", status)
	}
	db.Find(&tasks)
	return c.JSON(tasks)
}

// @Summary Get task by ID
// @Tags tasks
// @Param id path int true "Task ID"
// @Success 200 {object} models.Task
// @Router /tasks/{id} [get]
func GetTask(c *fiber.Ctx) error {
	id := c.Params("id")
	var task models.Task
	if err := database.DB.First(&task, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Task not found"})
	}
	return c.JSON(task)
}

// @Summary Create task
// @Tags tasks
// @Param task body models.Task true "Task JSON"
// @Success 201 {object} models.Task
// @Router /tasks [post]
func CreateTask(c *fiber.Ctx) error {
	task := new(models.Task)
	if err := c.BodyParser(task); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}
	if task.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Title is required"})
	}
	database.DB.Create(&task)
	return c.Status(201).JSON(task)
}

// @Summary Update task
// @Tags tasks
// @Param id path int true "Task ID"
// @Param task body models.Task true "Task JSON"
// @Success 200 {object} models.Task
// @Router /tasks/{id} [put]
func UpdateTask(c *fiber.Ctx) error {
	id := c.Params("id")
	var task models.Task
	if err := database.DB.First(&task, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Task not found"})
	}
	if err := c.BodyParser(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}
	database.DB.Save(&task)
	return c.JSON(task)
}

// @Summary Delete task
// @Tags tasks
// @Param id path int true "Task ID"
// @Success 204
// @Router /tasks/{id} [delete]
func DeleteTask(c *fiber.Ctx) error {
	id := c.Params("id")
	database.DB.Delete(&models.Task{}, id)
	return c.SendStatus(204)
}

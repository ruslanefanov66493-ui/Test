package main

import (
	_ "task-manager/docs"
	"task-manager/internal/database"
	"task-manager/internal/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
)

// @title Task Manager API
// @version 1.0
// @host localhost:3000
// @BasePath /api
func main() {
	database.ConnectDB()
	app := fiber.New()
	app.Use(logger.New())

	api := app.Group("/api")
	api.Get("/tasks", handlers.GetTasks)
	api.Get("/tasks/:id", handlers.GetTask)
	api.Post("/tasks", handlers.CreateTask)
	api.Put("/tasks/:id", handlers.UpdateTask)
	api.Delete("/tasks/:id", handlers.DeleteTask)

	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Static("/", "./public")

	app.Listen(":3000")
}

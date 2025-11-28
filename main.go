package main

import (
	"github.com/thanunbenz/go-api-todo-list/database"
	"github.com/thanunbenz/go-api-todo-list/models"
	"github.com/thanunbenz/go-api-todo-list/routers"

	"github.com/gofiber/fiber/v2"
)

func main() {

	database.ConnectDB()
	database.DB.AutoMigrate(&models.Todo{})

	app := fiber.New()
	port := ":3000"

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"Status":  "success",
			"Message": "ok",
		})
	})

	// Setup todo routes
	routers.SetupTodoRoutes(app)

	app.Listen(port)

}
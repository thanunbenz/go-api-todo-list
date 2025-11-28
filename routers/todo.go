package routers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/thanunbenz/go-api-todo-list/controllers"
	"github.com/thanunbenz/go-api-todo-list/database"
)

func SetupTodoRoutes(app *fiber.App) {
	// Initialize the database reference for controllers
	controllers.DB = database.DB

	api := app.Group("/api")

	// Todo routes
	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"Status":  "success",
			"Message": "ok",
		})
	})
	api.Post("/todos", controllers.CreateTodo)
	api.Get("/todos", controllers.GetAllTodos)
	api.Get("/todos/:id", controllers.GetTodoByID)
	api.Put("/todos/:id", controllers.UpdateTodoByID)
	api.Delete("/todos/:id", controllers.DeleteTodoByID)
}

package controllers

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	Title       string `json:"title" gorm:"not null"`
	Description string `json:"description"`
	Completed   bool   `json:"completed" gorm:"default:false"`
}

var DB *gorm.DB

func CreateTodo(c *fiber.Ctx) error {
	todo := new(Todo)

	if err := c.BodyParser(todo); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	// Validate required fields
	if todo.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Title is required",
		})
	}

	// Save to database
	if err := DB.Create(todo).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to create todo",
			"error":   err.Error(),
		})
	}

	// Return success response
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Todo created successfully",
		"data":    todo,
	})
}

func GetAllTodos(c *fiber.Ctx) error {
	var todos []Todo

	if err := DB.Find(&todos).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve todos",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Todos retrieved successfully",
		"data":    todos,
	})
}

func GetTodoByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var todo Todo

	if err := DB.First(&todo, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Todo not found",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Todo retrieved successfully",
		"data":    todo,
	})
}

func UpdateTodoByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var todo Todo
	if err := DB.First(&todo, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Todo not found",
			"error":   err.Error(),
		})
	}

	if err := c.BodyParser(&todo); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid body",
			"error":   err.Error(),
		})
	}

	if err := DB.Model(&todo).Updates(todo).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to update todo",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Todo retrieved successfully",
		"data":    todo,
	})
}

func DeleteTodoByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var todo Todo

	if err := DB.First(&todo, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Todo not found",
			"error":   err.Error(),
		})
	}

	if err := DB.Delete(&todo, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to delete todo",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Todo deleted successfully",
	})
}

func TestContoller(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Test controller is working!",
	})
}

package main

import (
	"fiber-api/dal"
	"fiber-api/database"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)
var validate=validator.New()

func main() {
	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error{
		return c.SendString("Hello Todo App")
	})

	type TodoAdd struct{
		Title string `validate:"required"`
	}

	app.Post("/todos/add", func (c *fiber.Ctx) error  {
		t := new(TodoAdd)

		if err := c.BodyParser(t); err!=nil{
			return c.Status(400).JSON(fiber.Map{
				"message":"Bad Request",
			})
		}

		if err := validate.Struct(t); err!= nil{
			valErr := err.(validator.ValidationErrors)[0]
			message:=fmt.Sprintf("Field '%s', failed on '%s' with your value: '%s'",valErr.Field(),valErr.Tag(),valErr.Value())
			return c.Status(400).JSON(fiber.Map{
				"message": message,
			})
		}

		newTodo := dal.Todo{
			Title: t.Title,
		}
		res:=database.DB.Create(&newTodo)

		if res.Error != nil {
			return c.Status(500).JSON(fiber.Map{
				"message":"Failed to add todo",
			})
		}
		return c.Status(200).JSON(fiber.Map{
			"messages":"Todo added successfully",
		})
			
	})
	app.Listen("localhost:8080")
}
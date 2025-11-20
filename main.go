package main

import (
	"fiber-api/dal"
	"fiber-api/database"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error{
		return c.SendString("Hello Todo App")
	})

	type TodoAdd struct{
		Title string
	}

	app.Post("/todos/add", func (c *fiber.Ctx) error  {
		t := new(TodoAdd)

		if err := c.BodyParser(t); err!=nil{
			return err 
		}
		newTodo := dal.Todo{
			Title: t.Title,
		}
		res:=database.DB.Create(&newTodo)

		if res.Error != nil {
			return res.Error
		}
		return c.JSON(fiber.Map{
			"messages":"Todo added successfully",
		})
			
	})
	app.Listen("localhost:8080")
}
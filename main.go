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

	app.Listen("localhost:8080")
}
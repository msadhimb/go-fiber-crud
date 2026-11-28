package main

import (
	"golang-mark-ii-fiber/internal/api"
	"golang-mark-ii-fiber/internal/config"
	"golang-mark-ii-fiber/internal/connection"
	"golang-mark-ii-fiber/internal/repository"
	"golang-mark-ii-fiber/internal/service"

	"github.com/gofiber/fiber/v3"
)

func main() {

	cnf := config.Get()
	dbConnection := connection.GetDatabase(cnf.Database)

	app := fiber.New()

	customerRepository := repository.NewCustomer(dbConnection)

	customerService := service.NewCustomer(customerRepository)

	api.NewCustomer(app, customerService)

	_ = app.Listen(cnf.Server.Host + ":" + cnf.Server.Port)
}
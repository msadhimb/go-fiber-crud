package api

import (
	"context"
	"golang-mark-ii-fiber/domain"
	"golang-mark-ii-fiber/dto"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

type customerApi struct {
	customerService domain.CustomerService
}

func NewCustomer(app *fiber.App, customerService domain.CustomerService) {
	ca := customerApi{
		customerService: customerService,
	}

	app.Get("/customers", ca.Index)
	app.Post("/customers", ca.Store)
	app.Get("/customers/:id", ca.Show)
	app.Put("/customers/:id", ca.Update)
	app.Delete("/customers/:id", ca.Delete)
}

func (ca *customerApi) Index(ctx fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := ca.customerService.Index(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.CreateResponseError(
			http.StatusInternalServerError,
			err.Error(),
		))
	}

	return ctx.JSON(dto.CreateResponseSuccess(http.StatusOK,res))
}

func (ca *customerApi) Show(ctx fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	res, err := ca.customerService.Show(c, id)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.CreateResponseError(
			http.StatusInternalServerError,
			err.Error(),
		))
	}

	return ctx.JSON(dto.CreateResponseSuccess(http.StatusOK, res))
}

func (ca *customerApi) Store(ctx fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.UserRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dto.CreateResponseError(
			http.StatusBadRequest,
			err.Error(),
		))
	}

	res, err := ca.customerService.Create(c, &req)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.CreateResponseError(
			http.StatusInternalServerError,
			err.Error(),
		))
	}

	return ctx.JSON(dto.CreateResponseSuccess(http.StatusCreated, res))
}

func (ca *customerApi) Update(ctx fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	var req dto.UserRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dto.CreateResponseError(
			http.StatusBadRequest,
			err.Error(),
		))
	}

	res, err := ca.customerService.Update(c, &req, id)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.CreateResponseError(
			http.StatusInternalServerError,
			err.Error(),
		))
	}

	return ctx.JSON(dto.CreateResponseSuccess(http.StatusOK, res))
}

func (ca *customerApi) Delete(ctx fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	err := ca.customerService.Delete(c, id)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dto.CreateResponseError(
			http.StatusInternalServerError,
			err.Error(),
		))
	}

	return ctx.JSON(dto.CreateResponseSuccess(http.StatusOK, "Customer deleted successfully"))
}
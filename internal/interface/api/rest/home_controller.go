package rest

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type HomeController struct {
}

func NewHomeController(e *echo.Echo) *HomeController {
	controller := &HomeController{}

	e.GET("/api/v1/", controller.GetHomeController)

	return controller
}

func (sc *HomeController) GetHomeController(c echo.Context) error {

	return c.JSON(http.StatusOK, "HELLO WORLD")
}

package handlers

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

type WebHandler struct {}

func WebHandlerNew() *WebHandler {
	return &WebHandler{}
}

func (h *WebHandler) RenderLogin(c echo.Context) error {
	log.Printf("[%s] GET /login", c.RealIP())

	return c.Render(http.StatusOK, "login", map[string]any{})
}

func (h *WebHandler) RenderDash(c echo.Context) error {
	log.Printf("[%s] GET /dash", c.RealIP())

	return c.Render(http.StatusOK, "dash", map[string]any{})
}
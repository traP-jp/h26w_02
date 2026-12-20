package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (h *Handler) GetHealth(c *echo.Context) error {
	if err := h.repo.Ping(c.Request().Context()); err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

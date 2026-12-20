package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
)

func (h *Handler) GetStampImage(c *echo.Context, name string) error {
	if h.bot == nil {
		return c.NoContent(http.StatusServiceUnavailable)
	}
	mediaType, data, err := h.bot.StampImage(c.Request().Context(), name)
	if errors.Is(err, bot.ErrStampNotFound) {
		return c.NoContent(http.StatusNotFound)
	}
	if err != nil {
		return c.NoContent(http.StatusBadGateway)
	}
	headers := c.Response().Header()
	headers.Set("Cache-Control", "private, max-age=3600")
	headers.Set("X-Content-Type-Options", "nosniff")
	// Keep uploaded SVGs isolated even when opened directly in a browser tab.
	headers.Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	return c.Blob(http.StatusOK, mediaType, data)
}

func (*MockHandler) GetStampImage(c *echo.Context, _ string) error {
	return c.NoContent(http.StatusNotFound)
}

package handler

import (
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

func (h *MockHandler) GetCurrentPrompt(c *echo.Context) error {
	h.mu.RLock()
	if len(h.prompts) == 0 {
		h.mu.RUnlock()
		return c.NoContent(http.StatusNoContent)
	}
	p := slices.MinFunc(h.prompts, func(a, b api.Prompt) int {
		return compareNewest(a.Message.CreatedAt, a.Id, b.Message.CreatedAt, b.Id)
	})
	h.mu.RUnlock()
	return c.JSON(http.StatusOK, p)
}

// In USE_MOCK mode reactions only update the local in-memory timeline.
// No external identity or authorization token is issued.
func (*MockHandler) GetMe(c *echo.Context) error {
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, api.User(mockUser))
}

func (*MockHandler) GetStampSession(c *echo.Context) error {
	c.Response().Header().Set("Cache-Control", "no-store")
	_, err := c.Request().Cookie("demo-disconnected")
	enabled := err == http.ErrNoCookie
	return c.JSON(http.StatusOK, api.StampSession{Available: enabled, Connected: enabled, UserId: &mockUser.Id})
}

func (*MockHandler) ConnectStamps(c *echo.Context) error {
	return c.NoContent(http.StatusForbidden)
}

func (*MockHandler) CompleteStampAuth(c *echo.Context, _ api.CompleteStampAuthParams) error {
	return c.Redirect(http.StatusSeeOther, "/#stamp-denied")
}

func (*MockHandler) DisconnectStamps(c *echo.Context) error {
	http.SetCookie(c.Response(), &http.Cookie{Name: "demo-disconnected", Value: "1", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return c.NoContent(http.StatusNoContent)
}

func (h *MockHandler) AddWStamp(c *echo.Context, id uuid.UUID) error {
	if _, err := c.Request().Cookie("demo-disconnected"); err == nil {
		return c.NoContent(http.StatusUnauthorized)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for i := range h.jokes {
		if h.jokes[i].Id == id {
			h.jokes[i].WStampCount++
			h.jokes[i].TotalStampCount++
			return c.NoContent(http.StatusNoContent)
		}
	}
	return c.NoContent(http.StatusNotFound)
}

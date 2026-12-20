package handler

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"gorm.io/gorm"
)

var userNamePattern = regexp.MustCompile(`^([a-zA-Z0-9_-]{1,32}|Webhook#[a-zA-Z0-9_-]{22})$`)

var errNoUser = errors.New("no authenticated user")

// Enable only behind a proxy which overwrites both headers on every request.
func (h *Handler) currentUser(c *echo.Context) (*model.User, error) {
	c.Response().Header().Set("Cache-Control", "no-store")
	header := c.Request().Header
	name := header.Get("X-Showcase-User")
	if !h.TrustShowcase || header.Get("X-Forward-Auth-Type") != "hard" || !userNamePattern.MatchString(name) {
		return nil, errNoUser
	}
	ctx := c.Request().Context()
	if h.bot != nil {
		u, err := h.bot.FetchUserByName(ctx, name)
		if err != nil {
			return nil, err
		}
		if u == nil || u.Name != name || u.Bot {
			return nil, errNoUser
		}
		id, err := uuid.Parse(u.Id)
		if err != nil {
			return nil, err
		}
		user := &model.User{ID: id, Name: name, DisplayName: u.DisplayName}
		return user, h.repo.UpsertUser(ctx, user)
	}
	users, err := h.repo.ListUsers(ctx, &name)
	if err != nil {
		return nil, err
	}
	if len(users) != 1 {
		return nil, errNoUser
	}
	return &users[0], nil
}

func userError(c *echo.Context, err error) error {
	if errors.Is(err, errNoUser) {
		return c.JSON(http.StatusUnauthorized, api.Error{Code: "UNAUTHORIZED", Message: "Login required."})
	}
	return internalError(c, err)
}

func (h *Handler) GetMe(c *echo.Context) error {
	u, err := h.currentUser(c)
	if err != nil {
		return userError(c, err)
	}
	return c.JSON(http.StatusOK, userDTO(*u))
}

func (h *Handler) ListUsers(c *echo.Context, p api.ListUsersParams) error {
	if p.Name != nil && !userNamePattern.MatchString(*p.Name) {
		return c.JSON(400, invalidQuery("name", "Name must be a valid traQ username."))
	}
	users, err := h.repo.ListUsers(c.Request().Context(), p.Name)
	if err != nil {
		return internalError(c, err)
	}
	items := make([]api.User, len(users))
	for i, u := range users {
		items[i] = userDTO(u)
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handler) GetUser(c *echo.Context, id uuid.UUID) error {
	u, err := h.repo.GetUser(c.Request().Context(), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.JSON(404, api.Error{Code: "USER_NOT_FOUND", Message: "User was not found."})
	}
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, userDTO(*u))
}

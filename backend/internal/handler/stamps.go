package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"gorm.io/gorm"
)

func (h *Handler) stampUser(ctx *echo.Context) (api.User, error) {
	ctx.Response().Header().Set("Cache-Control", "no-store")
	if h.Stamps == nil || h.bot == nil {
		return api.User{}, errNoUser
	}
	if ctx.Request().Method != http.MethodGet && !h.Stamps.SameOrigin(ctx.Request()) {
		return api.User{}, errNoUser
	}
	user, err := h.currentUser(ctx)
	if err != nil {
		return api.User{}, err
	}
	return userDTO(*user), nil
}

func (h *Handler) GetStampSession(ctx *echo.Context) error {
	user, err := h.stampUser(ctx)
	if err == errNoUser {
		return ctx.JSON(http.StatusOK, api.StampSession{})
	}
	if err != nil {
		return userError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, api.StampSession{
		Available: true, UserId: &user.Id, Connected: h.Stamps.Connected(ctx.Request(), user.Id),
	})
}

func (h *Handler) ConnectStamps(ctx *echo.Context) error {
	user, err := h.stampUser(ctx)
	if err != nil || h.Stamps.Connected(ctx.Request(), user.Id) {
		return ctx.NoContent(http.StatusForbidden)
	}
	return ctx.JSON(http.StatusOK, map[string]string{"url": h.Stamps.Start(ctx.Response(), user.Id)})
}

func (h *Handler) CompleteStampAuth(ctx *echo.Context, _ api.CompleteStampAuthParams) error {
	ctx.Response().Header().Set("Referrer-Policy", "no-referrer")
	user, err := h.stampUser(ctx)
	if err == nil && h.Stamps.Complete(ctx.Response(), ctx.Request(), user.Id) {
		return ctx.Redirect(http.StatusSeeOther, "/#stamp-connected")
	}
	return ctx.Redirect(http.StatusSeeOther, "/#stamp-denied")
}

func (h *Handler) DisconnectStamps(ctx *echo.Context) error {
	user, err := h.stampUser(ctx)
	if err != nil {
		return ctx.NoContent(http.StatusForbidden)
	}
	if err := h.Stamps.Disconnect(ctx.Response(), ctx.Request(), user.Id); err != nil {
		return ctx.NoContent(http.StatusBadGateway)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (h *Handler) AddWStamp(ctx *echo.Context, jokeID uuid.UUID) error {
	user, err := h.stampUser(ctx)
	if err != nil || !h.Stamps.Connected(ctx.Request(), user.Id) {
		return ctx.NoContent(http.StatusUnauthorized)
	}
	joke, err := h.repo.GetJoke(ctx.Request().Context(), jokeID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ctx.NoContent(http.StatusNotFound)
	}
	if err != nil {
		return internalError(ctx, err)
	}
	stampID, err := uuid.Parse(h.bot.WStampID())
	if err != nil || stampID == uuid.Nil {
		return ctx.NoContent(http.StatusBadGateway)
	}
	status := h.Stamps.Add(ctx.Request(), user.Id, joke.MessageID, stampID)
	if status == http.StatusNoContent {
		// Read the authoritative counts, since a BOT event can arrive before the POST returns.
		if err := h.Channel.RefreshCounts(ctx.Request().Context(), joke.MessageID); err != nil {
			ctx.Logger().Warn("failed to refresh stamp counts after successful write")
		}
	}
	return ctx.NoContent(status)
}

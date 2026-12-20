package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

func (*MockHandler) GetCurrentPrompt(ctx *echo.Context) error {
	return ctx.NoContent(http.StatusNotImplemented)
}

// 認証・スタンプ API の実装までは、未ログインかつ連携無効として扱う。
func (*MockHandler) GetMe(ctx *echo.Context) error {
	ctx.Response().Header().Set("Cache-Control", "no-store")
	return ctx.JSON(http.StatusUnauthorized, api.Error{Code: "UNAUTHORIZED", Message: "Login required."})
}

func (*MockHandler) GetStampSession(ctx *echo.Context) error {
	ctx.Response().Header().Set("Cache-Control", "no-store")
	return ctx.JSON(http.StatusOK, api.StampSession{})
}

func (*MockHandler) ConnectStamps(ctx *echo.Context) error {
	return ctx.NoContent(http.StatusNotImplemented)
}

func (*MockHandler) CompleteStampAuth(ctx *echo.Context, _ api.CompleteStampAuthParams) error {
	return ctx.NoContent(http.StatusNotImplemented)
}

func (*MockHandler) DisconnectStamps(ctx *echo.Context) error {
	return ctx.NoContent(http.StatusNotImplemented)
}

func (*MockHandler) AddWStamp(ctx *echo.Context, _ uuid.UUID) error {
	return ctx.NoContent(http.StatusNotImplemented)
}

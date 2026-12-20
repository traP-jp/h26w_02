package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/traP-jp/h26w_02/backend/internal/api"
)

func (h *Handler) GetPrompt(
	ctx *echo.Context,
	promptID api.PromptId,
) error {
	prompt, err := h.repo.GetPrompt(
		ctx.Request().Context(),
		promptID,
	)

	// Prompt が見つからないとき
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ctx.JSON(
			http.StatusNotFound,
			api.Error{
				Code:    "PROMPT_NOT_FOUND",
				Message: "Prompt was not Found.",
			},
		)
	}

	// その他のエラー
	if err != nil {
		return ctx.JSON(
			http.StatusInternalServerError,
			api.Error{
				Code:    "INTERNAL_ERROR",
				Message: "Could not get prompt.",
			},
		)
	}

	return ctx.JSON(
		http.StatusOK,
		toAPIPrompt(*prompt),
	)
}

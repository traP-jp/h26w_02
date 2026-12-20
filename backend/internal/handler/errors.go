package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

// ParameterErrors formats binding errors returned by the generated routes.
func ParameterErrors(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		err := next(ctx)
		var httpErr *echo.HTTPError
		if !errors.As(err, &httpErr) || httpErr.Code != http.StatusBadRequest {
			return err
		}
		parameter, ok := strings.CutPrefix(httpErr.Message, "Invalid format for parameter ")
		if !ok {
			return err
		}
		field, _, _ := strings.Cut(parameter, ":")
		return ctx.JSON(http.StatusBadRequest, invalidQuery(field, httpErr.Message))
	}
}

func internalError(c *echo.Context, err error) error {
	c.Logger().Error("API operation failed", "route", c.Path(), "errorType", fmt.Sprintf("%T", err))
	return c.JSON(http.StatusInternalServerError, api.Error{Code: "INTERNAL_ERROR", Message: "Could not complete the request."})
}

func invalidQuery(field, message string) *api.Error {
	return &api.Error{Code: "INVALID_QUERY", Field: &field, Message: message}
}

func invalidBody(ctx *echo.Context, field, message string) error {
	return ctx.JSON(http.StatusBadRequest, api.Error{Code: "INVALID_BODY", Field: &field, Message: message})
}

func unsupportedMediaType(ctx *echo.Context, mediaType string) error {
	return ctx.JSON(http.StatusUnsupportedMediaType, api.Error{
		Code: "UNSUPPORTED_MEDIA_TYPE", Message: "Content-Type must be " + mediaType + ".",
	})
}

func promptNotFound(ctx *echo.Context) error {
	return ctx.JSON(http.StatusNotFound, api.Error{Code: "PROMPT_NOT_FOUND", Message: "Prompt was not found."})
}

package handler

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
	"gorm.io/gorm"
)

func (h *Handler) ListJokes(c *echo.Context, p api.ListJokesParams) error {
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, false)
	if bad != nil {
		return c.JSON(400, bad)
	}
	items, next, err := h.repo.ListJokes(c.Request().Context(), repository.ListJokesOptions{Limit: limit, Cursor: cursor})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, jokePage(items, next))
}

func (h *Handler) ListPromptJokes(c *echo.Context, id api.PromptId, p api.ListPromptJokesParams) error {
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, false)
	if bad != nil {
		return c.JSON(400, bad)
	}
	ctx := c.Request().Context()
	if _, err := h.repo.GetPrompt(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return promptNotFound(c)
	} else if err != nil {
		return internalError(c, err)
	}
	items, next, err := h.repo.ListPromptJokes(ctx, id, repository.ListJokesOptions{Limit: limit, Cursor: cursor, From: p.From})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, jokePage(items, next))
}

func (h *Handler) CreateJoke(c *echo.Context, id api.PromptId) error {
	r := c.Request()
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != echo.MIMEApplicationJSON {
		return unsupportedMediaType(c, echo.MIMEApplicationJSON)
	}
	var req api.CreateJoke
	decoder := json.NewDecoder(http.MaxBytesReader(c.Response(), r.Body, 1<<20))
	if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF || strings.TrimSpace(req.Body) == "" {
		return invalidBody(c, "body", "Provide a valid JSON body with non-blank text.")
	}
	prompt, err := h.repo.GetPrompt(r.Context(), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return promptNotFound(c)
	}
	if err != nil {
		return internalError(c, err)
	}
	author, name, err := h.postAuthor(c, req.Anonymous == nil || *req.Anonymous)
	if err != nil {
		return userError(c, err)
	}
	if h.bot == nil {
		return publishError(c, nil)
	}
	body := strings.TrimSpace(req.Body)
	sent, err := h.bot.PostJoke(r.Context(), prompt.MessageID.String(), body, name)
	if err != nil {
		return publishError(c, err)
	}
	msg, err := publishedMessage(sent, body, author)
	if err != nil {
		return publishError(c, err)
	}
	joke := model.Joke{ID: uuid.New(), PromptID: &id, Prompt: prompt, Message: msg}
	if err := h.repo.CreateJoke(r.Context(), &joke); err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusCreated, jokeDTO(joke))
}

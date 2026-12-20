package handler

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
	"github.com/traP-jp/h26w_02/backend/internal/service"
	"github.com/traPtitech/go-traq"
	"gorm.io/gorm"
)

func (h *Handler) ListPrompts(c *echo.Context, p api.ListPromptsParams) error {
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, false)
	if bad != nil {
		return c.JSON(400, bad)
	}
	items, next, err := h.repo.ListPrompts(c.Request().Context(), repository.ListPromptsOptions{Limit: limit, Cursor: cursor, From: p.From})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, promptPage(items, next))
}

func (h *Handler) GetCurrentPrompt(c *echo.Context) error {
	ctx := c.Request().Context()
	if h.Channel != nil {
		if err := h.Channel.Refresh(ctx); err != nil {
			return c.JSON(502, api.Error{Code: "TRAQ_FETCH_FAILED", Message: "Could not retrieve the latest prompt."})
		}
	}
	items, _, err := h.repo.ListPrompts(ctx, repository.ListPromptsOptions{Limit: 1})
	if err != nil {
		return internalError(c, err)
	}
	if len(items) == 0 {
		return c.NoContent(http.StatusNoContent)
	}
	return c.JSON(http.StatusOK, promptDTO(items[0]))
}

func (h *Handler) GetPrompt(c *echo.Context, id api.PromptId) error {
	prompt, err := h.repo.GetPrompt(c.Request().Context(), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return promptNotFound(c)
	}
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, promptDTO(*prompt))
}

const maxImageSize = 10 << 20

func (h *Handler) CreatePrompt(c *echo.Context) error {
	r := c.Request()
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != echo.MIMEMultipartForm {
		return unsupportedMediaType(c, echo.MIMEMultipartForm)
	}
	r.Body = http.MaxBytesReader(c.Response(), r.Body, maxImageSize+(1<<20))
	form, err := c.MultipartForm()
	if err != nil {
		return invalidBody(c, "body", "Provide a valid multipart form.")
	}
	body := strings.TrimSpace(r.PostForm.Get("body"))
	anonymous := true
	switch strings.ToLower(r.PostForm.Get("anonymous")) {
	case "", "true":
	case "false":
		anonymous = false
	default:
		return invalidBody(c, "anonymous", "Anonymous must be true or false.")
	}
	var image []byte
	var filename string
	if files := form.File["image"]; len(files) > 0 {
		if len(files) != 1 || files[0].Size > maxImageSize {
			return invalidBody(c, "image", "Provide a single image up to 10 MiB.")
		}
		f, err := files[0].Open()
		if err != nil {
			return invalidBody(c, "image", "Could not open the image.")
		}
		defer f.Close()
		image, err = io.ReadAll(f)
		if err != nil || !strings.HasPrefix(http.DetectContentType(image), "image/") {
			return invalidBody(c, "image", "Invalid image data.")
		}
		filename = files[0].Filename
	}
	if body == "" && len(image) == 0 {
		return invalidBody(c, "body", "Provide a body or an image.")
	}
	author, name, err := h.postAuthor(c, anonymous)
	if err != nil {
		return userError(c, err)
	}
	if h.bot == nil {
		return publishError(c, nil)
	}
	sent, err := h.bot.PostPrompt(r.Context(), body, filename, image, name)
	if err != nil {
		return publishError(c, err)
	}
	msg, err := publishedMessage(sent, body, author)
	if err != nil {
		return publishError(c, err)
	}
	prompt := model.Prompt{ID: uuid.New(), Message: msg}
	if err := h.repo.CreatePrompt(r.Context(), &prompt); err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusCreated, promptDTO(prompt))
}

func (h *Handler) postAuthor(c *echo.Context, anonymous bool) (*model.User, string, error) {
	if anonymous {
		return nil, "", nil
	}
	u, err := h.currentUser(c)
	if err != nil {
		return nil, "", err
	}
	return u, u.Name, nil
}

func publishedMessage(sent *traq.Message, body string, author *model.User) (model.Message, error) {
	if sent == nil || sent.CreatedAt.IsZero() {
		return model.Message{}, bot.ErrUnconfirmed
	}
	id, err := uuid.Parse(sent.Id)
	if err != nil || id == uuid.Nil {
		return model.Message{}, bot.ErrUnconfirmed
	}
	return model.Message{ID: id, CreatedAt: sent.CreatedAt.UTC().Truncate(time.Microsecond), Content: body,
		ImageURL: service.ImageURL(sent.Content), Author: author}, nil
}

func publishError(c *echo.Context, err error) error {
	if errors.Is(err, bot.ErrUnconfirmed) {
		return c.JSON(502, api.Error{Code: "TRAQ_PUBLISH_UNCONFIRMED", Message: "Check traQ before retrying."})
	}
	return c.JSON(502, api.Error{Code: "TRAQ_PUBLISH_FAILED", Message: "Could not publish to traQ."})
}

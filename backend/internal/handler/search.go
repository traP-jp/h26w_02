package handler

import (
	"math"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
)

func (h *Handler) Search(c *echo.Context, p api.SearchParams) error {
	if strings.TrimSpace(p.Q) == "" {
		return c.JSON(400, invalidQuery("q", "Provide a search query."))
	}
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, false)
	if bad != nil {
		return c.JSON(400, bad)
	}
	hits, next, err := h.repo.Search(c.Request().Context(), repository.SearchOptions{Query: p.Q, Limit: limit, Cursor: cursor})
	if err != nil {
		return internalError(c, err)
	}
	page := api.SearchPage{Items: make([]api.SearchPage_Items_Item, len(hits)), NextCursor: encodeCursor(next)}
	for i, hit := range hits {
		switch item := hit.(type) {
		case model.Prompt:
			err = page.Items[i].FromPromptHit(api.PromptHit{Type: api.PromptHitTypePrompt, Prompt: promptDTO(item)})
		case model.Joke:
			err = page.Items[i].FromJokeHit(api.JokeHit{Type: api.JokeHitTypeJoke, Joke: jokeDTO(item)})
		}
		if err != nil {
			return internalError(c, err)
		}
	}
	return c.JSON(http.StatusOK, page)
}

func (h *Handler) SearchPrompts(c *echo.Context, p api.SearchPromptsParams) error {
	if p.Q != nil && *p.Q == "" {
		return c.JSON(400, invalidQuery("q", "Search query must not be empty."))
	}
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, false)
	if bad != nil {
		return c.JSON(400, bad)
	}
	items, next, err := h.repo.SearchPrompts(c.Request().Context(), repository.SearchPromptsOptions{
		Query: p.Q, AuthorID: p.AuthorId, Anonymous: p.Anonymous, Limit: limit, Cursor: cursor,
	})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, promptPage(items, next))
}

func minCount(n *int, field string) (*uint32, *api.Error) {
	if n == nil {
		return nil, nil
	}
	if *n < 0 || uint64(*n) > math.MaxUint32 {
		return nil, invalidQuery(field, "Invalid stamp count.")
	}
	return new(uint32(*n)), nil
}

func (h *Handler) SearchJokes(c *echo.Context, p api.SearchJokesParams) error {
	if p.Q != nil && *p.Q == "" {
		return c.JSON(400, invalidQuery("q", "Search query must not be empty."))
	}
	w, bad := minCount(p.MinWStampCount, "minWStampCount")
	if bad != nil {
		return c.JSON(400, bad)
	}
	total, bad := minCount(p.MinTotalStampCount, "minTotalStampCount")
	if bad != nil {
		return c.JSON(400, bad)
	}
	sort := repository.SortNewest
	if p.Sort != nil {
		if !p.Sort.Valid() {
			return c.JSON(400, invalidQuery("sort", "Unknown search order."))
		}
		sort = repository.JokeSort(*p.Sort)
	}
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, sort != repository.SortNewest)
	if bad != nil {
		return c.JSON(400, bad)
	}
	items, next, err := h.repo.SearchJokes(c.Request().Context(), repository.SearchJokeOptions{
		Query: p.Q, AuthorID: p.AuthorId, PromptID: p.PromptId, Sort: &sort,
		MinWStampCount: w, MinTotalStampCount: total, Limit: limit, Cursor: cursor,
	})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, jokePage(items, next))
}

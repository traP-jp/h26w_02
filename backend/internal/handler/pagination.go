package handler

import (
	"encoding/base64"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/model"
)

// Page cursors are opaque to the client. A stamp-sorted query needs all three
// sort keys; chronological lists only use the timestamp and ID.
func pageParams(limit *int, raw *string, byCount bool) (int, *model.Cursor, *api.Error) {
	size := 10
	if limit != nil {
		size = *limit
	}
	if size < 1 || size > 100 {
		return 0, nil, invalidQuery("limit", "Limit must be between 1 and 100.")
	}
	if raw == nil {
		return size, nil, nil
	}
	var c model.Cursor
	if len(*raw) <= 512 {
		data, err := base64.RawURLEncoding.DecodeString(*raw)
		if err == nil && json.Unmarshal(data, &c) == nil && c.ID != uuid.Nil && !c.CreatedAt.IsZero() && (c.StampCount != nil) == byCount {
			return size, &c, nil
		}
	}
	return 0, nil, invalidQuery("cursor", "Invalid page cursor.")
}

func encodeCursor(c *model.Cursor) *string {
	if c == nil {
		return nil
	}
	data, err := json.Marshal(c)
	if err != nil {
		return nil
	}
	return new(base64.RawURLEncoding.EncodeToString(data))
}

func promptPage(items []model.Prompt, c *model.Cursor) api.PromptPage {
	page := api.PromptPage{Items: make([]api.Prompt, len(items)), NextCursor: encodeCursor(c)}
	for i, p := range items {
		page.Items[i] = promptDTO(p)
	}
	return page
}

func jokePage(items []model.Joke, c *model.Cursor) api.JokePage {
	page := api.JokePage{Items: make([]api.Joke, len(items)), NextCursor: encodeCursor(c)}
	for i, j := range items {
		page.Items[i] = jokeDTO(j)
	}
	return page
}

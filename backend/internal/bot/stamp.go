package bot

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrStampNotFound = errors.New("unknown stamp")

type stampCatalog struct {
	mu        sync.Mutex
	ids       map[string]uuid.UUID
	refreshAt time.Time
}

// Reuse the list fetched for :w: at startup. Refresh once per interval even
// if multiple cards request a newly added stamp at the same time.
func (b *Bot) stampID(ctx context.Context, name string) (uuid.UUID, error) {
	catalog := &b.stamps
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	if time.Now().After(catalog.refreshAt) {
		stamps, _, err := b.Ws.API().StampAPI.GetStamps(ctx).Execute()
		if err != nil {
			if catalog.ids == nil {
				return uuid.Nil, err
			}
			catalog.refreshAt = time.Now().Add(time.Minute)
		} else {
			ids := make(map[string]uuid.UUID, len(stamps))
			for _, s := range stamps {
				if id, err := uuid.Parse(s.Id); err == nil && id != uuid.Nil {
					ids[s.Name] = id
				}
			}
			catalog.ids = ids
			catalog.refreshAt = time.Now().Add(10 * time.Minute)
		}
	}
	id, ok := catalog.ids[name]
	if !ok {
		return uuid.Nil, ErrStampNotFound
	}
	return id, nil
}

func (b *Bot) StampImage(ctx context.Context, name string) (string, []byte, error) {
	id, err := b.stampID(ctx, name)
	if err != nil {
		return "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, traqAPIBaseURL+"/stamps/"+id.String()+"/image", nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", nil, ErrStampNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return "", nil, errors.New("traQ stamp request failed")
	}
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	switch mediaType {
	case "image/png", "image/jpeg", "image/gif", "image/svg+xml", "image/webp":
	default:
		return "", nil, errors.New("invalid traQ stamp media type")
	}
	const maxSize = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil || len(data) == 0 || len(data) > maxSize {
		return "", nil, errors.New("invalid traQ stamp image")
	}
	return mediaType, data, nil
}

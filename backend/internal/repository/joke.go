package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/model"
)

// CreateJoke

// GetJoke

// DeleteJokeByMessageID

// GetJokeByMessageID

// ListJokes

// ListPromptJokes

// UpdateStampCounts
func (r *Repository) UpdateStampCounts(
	ctx context.Context,
	messageID uuid.UUID,
	wCount uint32,
	totalCount uint32,
) error {
	return r.db.WithContext(ctx).
		Model(&model.Joke{}).
		Where("id = ?", messageID).
		Updates(map[string]any{
			"w_stamp_count":     wCount,
			"total_stamp_count": totalCount,
		}).Error
}

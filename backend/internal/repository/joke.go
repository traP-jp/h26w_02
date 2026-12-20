package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"gorm.io/gorm"
)

func (r *Repository) CreateJoke(
	ctx context.Context,
	joke *model.Joke,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := New(tx)

		if joke.Message.Author != nil {
			if err := repo.UpsertUser(ctx, joke.Message.Author); err != nil {
				return err
			}

			joke.Message.AuthorID = &joke.Message.Author.ID
		}

		if err := repo.UpsertMessage(ctx, &joke.Message); err != nil {
			return err
		}

		joke.MessageID = joke.Message.ID

		return tx.Omit("Message", "Prompt").Create(joke).Error
	})
}

func (r *Repository) GetJoke(
	ctx context.Context,
	id uuid.UUID,
) (*model.Joke, error) {
	var joke model.Joke

	err := r.db.WithContext(ctx).
		Preload("Message.Author").
		Preload("Prompt.Message.Author").
		Where("id = ?", id).
		First(&joke).Error

	if err != nil {
		return nil, err
	}

	return &joke, nil
}

func (r *Repository) DeleteJokeByMessageID(
	ctx context.Context,
	messageID uuid.UUID,
) error {
	return r.db.WithContext(ctx).
		Where("message_id = ?", messageID).
		Delete(&model.Joke{}).Error

}

func (r *Repository) GetJokeByMessageID(
	ctx context.Context,
	messageID uuid.UUID,
) (*model.Joke, error) {
	var joke model.Joke

	err := r.db.WithContext(ctx).
		Preload("Message.Author").
		Preload("Prompt.Message.Author").
		Where("message_id = ?", messageID).
		First(&joke).Error

	if err != nil {
		return nil, err
	}

	return &joke, nil
}

type JokeSort string

const (
	SortNewest          JokeSort = "newest"
	SortWStampCount     JokeSort = "wStampCount"
	SortTotalStampCount JokeSort = "totalStampCount"
)

type ListJokesOptions struct {
	PromptID           *uuid.UUID
	From               *time.Time
	Limit              int
	Cursor             *model.Cursor
	Query              *string
	AuthorID           *uuid.UUID
	MinWStampCount     *uint32
	MinTotalStampCount *uint32
	Sort               JokeSort
}

func (r *Repository) ListJokes(
	ctx context.Context,
	opts ListJokesOptions,
) ([]model.Joke, *model.Cursor, error) {
	var jokes []model.Joke

	if opts.Limit < 1 {
		return nil, nil, errors.New("limit must be positive")
	}

	query := r.db.WithContext(ctx).
		Model(&model.Joke{}).
		Joins("JOIN messages ON messages.id = jokes.message_id").
		Preload("Message.Author").
		Preload("Prompt.Message.Author")

	// Option がついてたときの処理
	if opts.PromptID != nil {
		query = query.Where("jokes.prompt_id = ?", *opts.PromptID)
	}

	if opts.From != nil {
		query = query.Where("messages.created_at >= ?", *opts.From)
	}

	if opts.Query != nil {
		query = query.Where("messages.content LIKE ?", "%"+*opts.Query+"%")
	}

	if opts.AuthorID != nil {
		query = query.Where("messages.author_id = ?", *opts.AuthorID)
	}

	if opts.MinWStampCount != nil {
		query = query.Where(
			"jokes.w_stamp_count >= ?",
			*opts.MinWStampCount,
		)
	}

	if opts.MinTotalStampCount != nil {
		query = query.Where(
			"jokes.total_stamp_count >= ?",
			*opts.MinTotalStampCount,
		)
	}

	// Sort に使うスタンプの Column
	var stampColumn string

	switch opts.Sort {
	case SortWStampCount:
		stampColumn = "jokes.w_stamp_count"
	case SortTotalStampCount:
		stampColumn = "jokes.total_stamp_count"
	}

	// Cursor があるときの絞り込み
	if opts.Cursor != nil {
		cursor := opts.Cursor

		if stampColumn == "" {
			// 新着順
			query = query.Where(
				`messages.created_at < ?
                OR (messages.created_at = ? AND jokes.id < ?)`,
				cursor.CreatedAt,
				cursor.CreatedAt,
				cursor.ID,
			)

		} else {
			// スタンプ数順
			if cursor.StampCount == nil {
				return nil, nil, errors.New("stamp count is required in cursor")
			}

			query = query.Where(
				stampColumn+` < ?
                OR (`+stampColumn+` = ?
                    AND (
                        messages.created_at < ?
                        OR (
                            messages.created_at = ?
                            AND jokes.id < ?
                        )
                    )
                )`,
				*cursor.StampCount,
				*cursor.StampCount,
				cursor.CreatedAt,
				cursor.CreatedAt,
				cursor.ID,
			)
		}
	}

	// 新着順以外の時はスタンプ数順に並び変える
	if stampColumn != "" {
		query = query.Order(stampColumn + " DESC")
	}

	query = query.
		Order("messages.created_at DESC").
		Order("jokes.id DESC")

	err := query.
		Limit(opts.Limit + 1).
		Find(&jokes).Error

	if err != nil {
		return nil, nil, err
	}

	// 次のページが必要なときの処理
	var nextCursor *model.Cursor

	if len(jokes) > opts.Limit {
		jokes = jokes[:opts.Limit]
		last := jokes[len(jokes)-1]

		nextCursor = &model.Cursor{
			ID:        last.ID,
			CreatedAt: last.Message.CreatedAt,
		}

		switch opts.Sort {
		case SortWStampCount:
			nextCursor.StampCount = &last.WStampCount
		case SortTotalStampCount:
			nextCursor.StampCount = &last.TotalStampCount
		}
	}

	return jokes, nextCursor, nil
}

func (r *Repository) ListPromptJokes(
	ctx context.Context,
	promptID uuid.UUID,
	opts ListJokesOptions,
) ([]model.Joke, *model.Cursor, error) {
	opts.PromptID = &promptID

	return r.ListJokes(ctx, opts)
}

func (r *Repository) UpdateStampCounts(
	ctx context.Context,
	messageID uuid.UUID,
	wCount uint32,
	totalCount uint32,
) error {
	return r.db.WithContext(ctx).
		Model(&model.Joke{}).
		Where("message_id = ?", messageID).
		Updates(map[string]any{
			"w_stamp_count":     wCount,
			"total_stamp_count": totalCount,
		}).Error
}

package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

func (r *Repository) CreatePrompt(
	ctx context.Context,
	prompt *model.Prompt,
) error {
	// Message と Prompt を DB に入れる
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Repository の method を呼びたい
		repo := New(tx)

		// Message の Author が匿名じゃないとき、 DB を更新
		if prompt.Message.Author != nil {
			if err := repo.UpsertUser(ctx, prompt.Message.Author); err != nil {
				return err
			}

			prompt.Message.AuthorID = &prompt.Message.Author.ID
		}

		// Message を更新
		if err := repo.UpsertMessage(ctx, &prompt.Message); err != nil {
			return err
		}

		prompt.MessageID = prompt.Message.ID

		return tx.Omit("Message").Create(prompt).Error
	})
}

func (r *Repository) DeletePromptByMessageID(
	ctx context.Context,
	messageID uuid.UUID,
) error {
	return r.db.WithContext(ctx).
		Where("message_id = ?", messageID).
		Delete(&model.Prompt{}).Error
}

func (r *Repository) GetPrompt(
	ctx context.Context,
	id uuid.UUID,
) (*model.Prompt, error) {
	var prompt model.Prompt

	err := r.db.WithContext(ctx).
		Preload("Message.Author").
		Where("id = ?", id).
		First(&prompt).Error

	if err != nil {
		return nil, err
	}

	return &prompt, nil
}

func (r *Repository) GetPromptByMessageID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Prompt, error) {
	var prompt model.Prompt

	err := r.db.WithContext(ctx).
		Preload("Message.Author").
		Where("message_id = ?", id).
		First(&prompt).Error

	if err != nil {
		return nil, err
	}

	return &prompt, nil
}

type ListPromptsOptions struct {
	From     *time.Time
	Limit    int
	Cursor   *model.Cursor
	Query    *string
	AuthorID *uuid.UUID
}

func (r *Repository) ListPrompts(
	ctx context.Context,
	opts ListPromptsOptions,
) ([]model.Prompt, *model.Cursor, error) {
	var prompts []model.Prompt

	if opts.Limit < 1 {
		return nil, nil, errors.New("limit must be positive")
	}

	query := r.db.WithContext(ctx).
		Model(&model.Prompt{}).
		Joins("JOIN messages ON messages.id = prompts.message_id").
		Preload("Message.Author")

	// Option がついていたときの処理
	if opts.From != nil {
		query = query.Where("messages.created_at >= ?", *opts.From)
	}

	if opts.Cursor != nil {
		query = query.Where(
			`messages.created_at < ?
					OR (messages.created_at = ? AND prompts.id < ?)`,
			opts.Cursor.CreatedAt,
			opts.Cursor.CreatedAt,
			opts.Cursor.ID,
		)
	}

	if opts.Query != nil {
		query = query.Where(
			"messages.content LIKE ?",
			"%"+*opts.Query+"%",
		)
	}

	if opts.AuthorID != nil {
		query = query.Where(
			"messages.author_id = ?",
			*opts.AuthorID,
		)
	}

	err := query.Order("messages.created_at DESC").
		Order("prompts.id DESC").
		Limit(opts.Limit + 1).
		Find(&prompts).Error

	if err != nil {
		return nil, nil, err
	}

	// 次のページが必要なときの処理
	var nextCursor *model.Cursor

	if len(prompts) > opts.Limit {
		prompts = prompts[:opts.Limit]
		last := prompts[len(prompts)-1]

		nextCursor = &model.Cursor{
			ID:        last.ID,
			CreatedAt: last.Message.CreatedAt,
		}
	}

	return prompts, nextCursor, nil
}

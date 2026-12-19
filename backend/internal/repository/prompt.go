package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

// CreatePrompt

func (r *Repository) CreatePrompt(
	ctx context.Context,
	prompt *model.Prompt,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Omit("Author").
			Create(&prompt.Message).Error; err != nil {
			return err
		}

		prompt.MessageID = prompt.Message.ID

		return tx.Omit("Message").Create(prompt).Error
	})
}

// DeletePromptByMessageId

// GetPrompt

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

// GetPromptByMessageID

// ListPrompts

package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

func (r *Repository) UpsertMessage(
	ctx context.Context,
	message *model.Message,
) error {
	return r.db.WithContext(ctx).
		Omit("Author").
		Clauses(clause.OnConflict{
			DoUpdates: clause.AssignmentColumns(
				[]string{"content", "image_url"},
			),
		}).
		Create(message).Error
}

func (r *Repository) GetMessage(
	ctx context.Context,
	id uuid.UUID,
) (*model.Message, error) {
	var message model.Message

	err := r.db.WithContext(ctx).
		Preload("Author").
		Where("id = ?", id).
		First(&message).Error

	if err != nil {
		return nil, err
	}

	return &message, nil
}

func (r *Repository) DeleteMessage(
	ctx context.Context,
	id uuid.UUID,
) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&model.Message{}).Error
}

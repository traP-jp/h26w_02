package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Match on the unique traQ message ID. Preserve existing boQete IDs and authors
// when replaying a page, including posts already stored via the HTTP handlers.
func (r *Repository) ImportPosts(ctx context.Context, messages []model.Message, prompts []model.Prompt, jokes []model.Joke) error {
	if len(messages) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"content", "image_url"})}).Create(&messages).Error; err != nil {
			return err
		}
		if len(prompts) > 0 {
			if err := tx.Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).Create(&prompts).Error; err != nil {
				return err
			}
		}
		if len(jokes) > 0 {
			return tx.Omit(clause.Associations).Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"prompt_id", "w_stamp_count", "total_stamp_count"})}).Create(&jokes).Error
		}
		return nil
	})
}

func (r *Repository) PromptIDs(ctx context.Context, messageIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	ids := make(map[uuid.UUID]uuid.UUID)
	if len(messageIDs) == 0 {
		return ids, nil
	}
	var rows []model.Prompt
	err := r.db.WithContext(ctx).Select("id", "message_id").Where("message_id IN ?", messageIDs).Find(&rows).Error
	for _, row := range rows {
		ids[row.MessageID] = row.ID
	}
	return ids, err
}

func (r *Repository) UpsertUsers(ctx context.Context, users []model.User) error {
	if len(users) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"name", "display_name"})}).CreateInBatches(&users, 500).Error
}

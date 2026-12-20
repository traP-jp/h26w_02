package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

func (r *Repository) GetUser(
	ctx context.Context,
	id uuid.UUID,
) (*model.User, error) {
	var user model.User

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) ListUsers(
	ctx context.Context,
	name *string,
) ([]model.User, error) {
	var users []model.User

	query := r.db.WithContext(ctx).
		Model(&model.User{})

	if name != nil {
		query = query.Where("BINARY name = ?", *name)
	}

	err := query.Order("id").Find(&users).Error

	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *Repository) UpsertUser(
	ctx context.Context,
	user *model.User,
) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			DoUpdates: clause.AssignmentColumns(
				[]string{"name", "display_name"},
			),
		}).
		Create(user).Error
}

package repository

import (
	"context"

	"github.com/traP-jp/h26w_02/backend/internal/model"
	"gorm.io/gorm/clause"
)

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

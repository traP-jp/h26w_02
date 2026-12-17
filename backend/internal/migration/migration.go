package migration

import (
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Message{},
		&model.Prompt{},
		&model.Joke{},
	)
}

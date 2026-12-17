package model

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID        uuid.UUID  `gorm:"type:char(36);primaryKey"`
	Content   string     `gorm:"type:text;not null"`
	ImageURL  *string    `gorm:"type:text"`
	AuthorID  *uuid.UUID `gorm:"type:char(36)"`
	CreatedAt time.Time  `gorm:"type:datetime(6);not null;index;autoCreateTime:false"`

	Author *User `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`
}

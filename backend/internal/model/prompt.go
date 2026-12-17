package model

import "github.com/google/uuid"

type Prompt struct {
	ID        uuid.UUID `gorm:"type:char(36);primaryKey"`
	MessageID uuid.UUID `gorm:"type:char(36);not null;uniqueIndex"`

	Message Message `gorm:"foreignKey:MessageID;constraint:OnDelete:RESTRICT"`
}

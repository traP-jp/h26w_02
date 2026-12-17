package model

import "github.com/google/uuid"

type Joke struct {
	ID              uuid.UUID `gorm:"type:char(36);primaryKey"`
	PromptID        uuid.UUID `gorm:"type:char(36);not null;index"`
	MessageID       uuid.UUID `gorm:"type:char(36);not null;uniqueIndex"`
	WStampCount     uint32    `gorm:"not null;default:0;index"`
	TotalStampCount uint32    `gorm:"not null;default:0;index;check:w_stamp_count <= total_stamp_count"`

	Prompt  Prompt  `gorm:"foreignKey:PromptID;constraint:OnDelete:RESTRICT"`
	Message Message `gorm:"foreignKey:MessageID;constraint:OnDelete:RESTRICT"`
}

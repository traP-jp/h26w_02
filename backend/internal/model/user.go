package model

import "github.com/google/uuid"

type User struct {
	ID          uuid.UUID `gorm:"type:char(36);primaryKey"`
	Name        string    `gorm:"type:varchar(32);not null;index"`
	DisplayName string    `gorm:"type:varchar(32);not null"`
}

package model

import (
	"time"

	"github.com/google/uuid"
)

type Cursor struct {
	ID         uuid.UUID
	CreatedAt  time.Time
	StampCount *uint32  // w の数か total の数が入る
}

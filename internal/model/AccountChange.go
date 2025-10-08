package model

import (
	"time"
)

type AccountChange struct {
	ID         uint   `gorm:"primaryKey"`
	Pubkey     string `gorm:"index;size:64"`
	Lamports   int64
	Owner      string `gorm:"size:64"`
	Executable bool
	Data       []byte `gorm:"type:bytea"`
	Slot       int64  `gorm:"index"`
	RawID      uint   `gorm:"index"`
	CreatedAt  time.Time
}

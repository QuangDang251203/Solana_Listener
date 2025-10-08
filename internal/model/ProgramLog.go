package model

import (
	"time"
)

type ProgramLog struct {
	ID        uint   `gorm:"primaryKey"`
	Signature string `gorm:"index;size:128"`
	ProgramID string `gorm:"index;size:64"`
	Logs      string `gorm:"type:text"`
	Slot      int64  `gorm:"slot"`
	RawID     uint   `gorm:"index"`
	CreatedAt time.Time
}

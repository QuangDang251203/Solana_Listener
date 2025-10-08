package model

import (
	"time"
)

type SlotNotification struct {
	ID        uint  `gorm:"primaryKey"`
	Slot      int64 `gorm:"index"`
	Parent    *int64
	Root      *int64
	RawID     uint `gorm:"index"`
	CreatedAt time.Time
}

package model

import (
	"encoding/json"
	"time"
)

type SignatureStatus struct {
	ID        uint   `gorm:"primaryKey"`
	Signature string `gorm:"index;size:128"`
	Confirmed bool
	Finalized bool
	Err       json.RawMessage `gorm:"type:jsonb"`
	Slot      *int64
	RawID     uint `gorm:"index"`
	CreatedAt time.Time
}

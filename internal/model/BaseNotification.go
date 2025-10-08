package model

import (
	"encoding/json"
	"time"
)

type BaseNotification struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	Type      string          `gorm:"index" json:"type"`
	Topic     string          `gorm:"index" json:"topic"`
	Slot      *int64          `gorm:"slot" json:"slot"`
	Raw       json.RawMessage `gorm:"type:jsonb" json:"raw"`
	CreatedAt time.Time       `json:"created_at"`
}

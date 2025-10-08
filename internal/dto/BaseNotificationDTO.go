package dto

import (
	"SolanaListener/internal/validate"
	"encoding/json"
	"time"
)

type BaseNotificationDTO struct {
	ID        uint            `json:"id,omitempty"`
	Type      string          `json:"type" validate:"required"`
	Topic     string          `json:"topic,omitempty"`
	Slot      *int64          `json:"slot,omitempty"`
	Raw       json.RawMessage `json:"raw" validate:"required"`
	CreatedAt *time.Time      `json:"created_at,omitempty"`
}

func (d *BaseNotificationDTO) Validate() error {
	return validate.Validate.Struct(d)
}

type BaseNotificationUpdateDTO struct {
	Type  string `json:"type,omitempty"`
	Topic string `json:"topic,omitempty"`
	Slot  *int64 `json:"slot,omitempty"`
}

func (d *BaseNotificationUpdateDTO) Validate() error {
	// Use a lighter validation or skip for updates
	// Since this is for partial updates, we don't require all fields
	return nil
}

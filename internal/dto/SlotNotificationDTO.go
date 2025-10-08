package dto

import (
	"SolanaListener/internal/validate"
	"time"
)

type SlotNotificationDTO struct {
	ID        uint       `json:"id,omitempty"`
	Slot      int64      `json:"slot" validate:"required,gte=0"`
	Parent    *int64     `json:"parent,omitempty"`
	Root      *int64     `json:"root,omitempty"`
	RawID     uint       `json:"raw_id,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

func (d *SlotNotificationDTO) Validate() error {
	return validate.Validate.Struct(d)
}

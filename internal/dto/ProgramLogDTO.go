package dto

import (
	"SolanaListener/internal/validate"
	"time"
)

type ProgramLogDTO struct {
	ID        uint       `json:"id,omitempty"`
	Signature string     `json:"signature" validate:"required"`
	ProgramID string     `json:"program_id,omitempty" validate:"omitempty,base58"`
	Logs      []string   `json:"logs,omitempty" validate:"dive,required"`
	Slot      int64      `json:"slot" validate:"gte=0"`
	RawID     uint       `json:"raw_id,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

func (d *ProgramLogDTO) Validate() error {
	return validate.Validate.Struct(d)
}

package dto

import (
	"SolanaListener/internal/validate"
	"time"
)

type AccountChangeDTO struct {
	ID         uint       `json:"id,omitempty"`
	Pubkey     string     `json:"pubkey" validate:"required,base58"`
	Lamports   int64      `json:"lamports" validate:"gte=0"`
	Owner      string     `json:"owner,omitempty"`
	Executable bool       `json:"executable"`
	Data       []byte     `json:"data,omitempty"`
	Slot       int64      `json:"slot" validate:"gte=0"`
	RawID      uint       `json:"raw_id,omitempty"`
	CreatedAt  *time.Time `json:"created_at,omitempty"`
}

func (d *AccountChangeDTO) Validate() error {
	return validate.Validate.Struct(d)
}

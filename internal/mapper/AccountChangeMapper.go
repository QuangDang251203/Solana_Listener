package mapper

import (
	"SolanaListener/internal/dto"
	"SolanaListener/internal/model"
	"time"
)

func AccountChangeDTOToEntity(d *dto.AccountChangeDTO) *model.AccountChange {
	ent := &model.AccountChange{
		ID:         d.ID,
		Pubkey:     d.Pubkey,
		Lamports:   d.Lamports,
		Owner:      d.Owner,
		Executable: d.Executable,
		Data:       d.Data,
		Slot:       d.Slot,
		RawID:      d.RawID,
	}
	if d.CreatedAt != nil {
		ent.CreatedAt = *d.CreatedAt
	} else {
		ent.CreatedAt = time.Now().UTC()
	}
	return ent
}

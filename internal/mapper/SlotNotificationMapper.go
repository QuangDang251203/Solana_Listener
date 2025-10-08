package mapper

import (
	"SolanaListener/internal/dto"
	"SolanaListener/internal/model"
	"time"
)

func SlotNotificationDTOToEntity(d *dto.SlotNotificationDTO) *model.SlotNotification {
	ent := &model.SlotNotification{
		ID:     d.ID,
		Slot:   d.Slot,
		Parent: d.Parent,
		Root:   d.Root,
		RawID:  d.RawID,
	}
	if d.CreatedAt != nil {
		ent.CreatedAt = *d.CreatedAt
	} else {
		ent.CreatedAt = time.Now().UTC()
	}
	return ent
}

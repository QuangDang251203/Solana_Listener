package mapper

import (
	"SolanaListener/internal/dto"
	"SolanaListener/internal/model"
	"time"
)

func BaseNotificationDTOToEntity(d *dto.BaseNotificationDTO) *model.BaseNotification {
	ent := &model.BaseNotification{
		ID:   d.ID,
		Type: d.Type,
		Raw:  d.Raw,
	}
	if d.Topic != "" {
		ent.Topic = d.Topic
	}
	if d.Slot != nil {
		ent.Slot = d.Slot
	}
	if d.CreatedAt != nil {
		ent.CreatedAt = *d.CreatedAt
	} else {
		ent.CreatedAt = time.Now().UTC()
	}
	return ent
}

func BaseNotificationUpdateDTOToMap(d *dto.BaseNotificationUpdateDTO) map[string]interface{} {
	updates := make(map[string]interface{})

	if d.Type != "" {
		updates["type"] = d.Type
	}

	if d.Topic != "" {
		updates["topic"] = d.Topic
	}

	if d.Slot != nil {
		updates["slot"] = d.Slot
	}

	return updates
}

package mapper

import (
	"SolanaListener/internal/dto"
	"SolanaListener/internal/model"
	"encoding/json"
	"time"
)

func ProgramLogDTOToEntity(d *dto.ProgramLogDTO) (*model.ProgramLog, error) {
	ent := &model.ProgramLog{
		ID:        d.ID,
		Signature: d.Signature,
		ProgramID: d.ProgramID,
		Slot:      d.Slot,
		RawID:     d.RawID,
	}
	if d.CreatedAt != nil {
		ent.CreatedAt = *d.CreatedAt
	} else {
		ent.CreatedAt = time.Now().UTC()
	}
	if d.Logs != nil {
		if b, err := json.Marshal(d.Logs); err != nil {
			return nil, err
		} else {
			ent.Logs = string(b)
		}
	}
	return ent, nil
}

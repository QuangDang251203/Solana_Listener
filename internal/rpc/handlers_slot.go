package rpc

import (
	"fmt"

	"SolanaListener/internal/dto"
	"SolanaListener/internal/mapper"
	"SolanaListener/internal/validate"

	"go.uber.org/zap"
)

func (c *RPCClient) parseAndSaveSlot(params map[string]interface{}, rawID uint) error {
	c.log.Info("[Begin] Parse and Save Slot", zap.Any("params", params))
	res, ok := params["result"].(map[string]interface{})
	if !ok {
		c.log.Error("No result in slot params")
		return fmt.Errorf("no result in slot params")
	}
	slot := int64(0)
	parent := (*int64)(nil)
	root := (*int64)(nil)
	if s, ok := res["slot"].(float64); ok {
		slot = int64(s)
	}
	if p, ok := res["parent"].(float64); ok {
		pp := int64(p)
		parent = &pp
	}
	if r, ok := res["root"].(float64); ok {
		rr := int64(r)
		root = &rr
	}
	snDTO := &dto.SlotNotificationDTO{
		Slot:   slot,
		Parent: parent,
		Root:   root,
		RawID:  rawID,
	}
	if err := snDTO.Validate(); err != nil {
		c.log.Error("SlotNotification validation failed", zap.Any("errors", validate.FormatValidationError(err)))
		// cập nhật BaseNotification (nếu muốn) hoặc return
		return fmt.Errorf("invalid slotNotification dto: %w", err)
	}
	sn := mapper.SlotNotificationDTOToEntity(snDTO)
	if err := c.repo.SaveSlotNotification(sn); err != nil {
		c.log.Error("parseAndSaveSlot SaveSlotNotification error: " + err.Error())
		return err
	}
	c.log.Info("[End] Save Slot Notification successfully")
	return nil
}

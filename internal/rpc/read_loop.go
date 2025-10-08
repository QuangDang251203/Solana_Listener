package rpc

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"SolanaListener/internal/dto"
	"SolanaListener/internal/mapper"
	"SolanaListener/internal/validate"

	"go.uber.org/zap"
)

// readLoop listens for all incoming messages and dispatches to parsers
func (c *RPCClient) ReadLoop() {
	for {
		select {
		case <-c.closeCh:
			return
		default:
		}

		if err := c.EnsureConnected(); err != nil {
			c.log.Error("EnsureConnected error: " + err.Error() + " retrying in 3s")
			time.Sleep(3 * time.Second)
			continue
		}

		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			c.log.Error("ReadMessage error: " + err.Error() + " reconnecting")
			c.connMu.Lock()
			if c.conn != nil {
				_ = c.conn.Close()
				c.conn = nil
			}
			c.connMu.Unlock()
			time.Sleep(1 * time.Second)
			continue
		}

		// ========== DTO PATTERN: Raw Message -> DTO -> Validate -> Entity -> Database ==========

		// 1. Create DTO from raw message
		baseNotificationDTO := &dto.BaseNotificationDTO{
			Type: "unknown",
			Raw:  json.RawMessage(msg),
		}

		// 2. Validate DTO
		if err := baseNotificationDTO.Validate(); err != nil {
			c.log.Error("BaseNotificationDTO validation failed",
				zap.Error(err),
				zap.Any("validation_errors", validate.FormatValidationError(err)))
			// Continue processing even if validation fails for audit purposes
		}

		// 3. Map DTO to Entity
		baseNotificationEntity := mapper.BaseNotificationDTOToEntity(baseNotificationDTO)

		// 4. Save entity to database using repository
		rawID, saveErr := c.repo.SaveBaseNotification(baseNotificationEntity)

		if saveErr != nil {
			c.log.Error("SaveBaseNotification Error: " + saveErr.Error())
			// Continue processing even if save fails
		} else {
			c.log.Info("BaseNotification saved",
				zap.Uint("id", rawID),
				zap.String("type", baseNotificationEntity.Type))
		}

		var root map[string]interface{}
		if err := json.Unmarshal(msg, &root); err != nil {
			c.log.Error("Json unmarshal root error: " + err.Error())
			continue
		}

		// Case: reply to our subscribe request -> {id, result}
		if root["id"] != nil && root["result"] != nil {
			if reqIDf, ok := root["id"].(float64); ok {
				reqID := uint64(reqIDf)
				if resNum, ok := root["result"].(float64); ok {
					serverSubID := int64(resNum)
					c.mapMu.Lock()
					if typ, found := c.reqIDToRequestType[reqID]; found {
						c.subIDToType[serverSubID] = typ
						delete(c.reqIDToRequestType, reqID)
						c.log.Info("Mapped serverSubID" + strconv.FormatInt(serverSubID, 10) + "->type" + typ)

						// ========== DTO PATTERN FOR UPDATES ==========
						// Create update DTO
						updateDTO := &dto.BaseNotificationUpdateDTO{
							Type:  "subscription_result",
							Topic: typ,
						}

						// Convert DTO to map using mapper
						updates := mapper.BaseNotificationUpdateDTOToMap(updateDTO)

						// Update using repository method
						if err := c.repo.UpdateBaseNotification(rawID, updates); err != nil {
							c.log.Error("Failed to update BaseNotification for subscription",
								zap.Uint("rawID", rawID),
								zap.Error(err))
						} else {
							c.log.Debug("BaseNotification updated for subscription",
								zap.Uint("rawID", rawID),
								zap.Any("updates", updates))
						}
					}
					c.mapMu.Unlock()
				}
			}
			continue
		}

		// Case: push notification
		if method, ok := root["method"].(string); ok && root["params"] != nil {
			params := root["params"].(map[string]interface{})
			var serverSubID int64 = -1
			if s, has := params["subscription"].(float64); has {
				serverSubID = int64(s)
			}
			var mappedType string
			if serverSubID != -1 {
				c.mapMu.Lock()
				mappedType = c.subIDToType[serverSubID]
				c.mapMu.Unlock()
			}

			// try extract slot
			var slot *int64
			if res, ok := params["result"].(map[string]interface{}); ok {
				if ctx, ok := res["context"].(map[string]interface{}); ok {
					if s, ok := ctx["slot"].(float64); ok {
						si := int64(s)
						slot = &si
					}
				}
			}

			// ========== DTO PATTERN FOR UPDATES ==========
			// Create update DTO for push notification
			updateDTO := &dto.BaseNotificationUpdateDTO{
				Type:  mappedType,
				Topic: fmt.Sprintf("sub-%d", serverSubID),
				Slot:  slot,
			}

			// Convert DTO to map using mapper
			updates := mapper.BaseNotificationUpdateDTOToMap(updateDTO)

			// Update using repository method
			if err := c.repo.UpdateBaseNotification(rawID, updates); err != nil {
				c.log.Error("Failed to update BaseNotification for push notification",
					zap.Uint("rawID", rawID),
					zap.Error(err))
			} else {
				c.log.Debug("BaseNotification updated for push notification",
					zap.Uint("rawID", rawID),
					zap.Any("updates", updates))
			}

			// dispatch to typed parsers
			if mappedType == "account" || mappedType == "program" || method == "accountNotification" {
				if err := c.parseAndSaveAccount(params, rawID); err != nil {
					c.log.Error("ParseAndSaveAccount error" + err.Error())
				}
				continue
			}
			if mappedType == "logs" || method == "logsNotification" {
				if err := c.parseAndSaveLogs(params, rawID); err != nil {
					c.log.Error("ParseAndSaveLogs error" + err.Error())
				}
				continue
			}
			if mappedType == "signature" || method == "signatureNotification" {
				if err := c.parseAndSaveSignature(params, rawID); err != nil {
					c.log.Error("ParseAndSaveSignature error" + err.Error())
				}
				continue
			}
			if mappedType == "slot" || method == "slotNotification" {
				if err := c.parseAndSaveSlot(params, rawID); err != nil {
					c.log.Error("ParseAndSaveSlot error" + err.Error())
				}
				continue
			}
			continue
		}
	}
}

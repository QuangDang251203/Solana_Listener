package rpc

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"SolanaListener/internal/dto"
	"SolanaListener/internal/mapper"
	"SolanaListener/internal/validate"

	"go.uber.org/zap"
)

func (c *RPCClient) parseAndSaveAccount(params map[string]interface{}, rawID uint) error {
	c.log.Info("[Begin] Parse and save Account", zap.Any("params", params))
	res, ok := params["result"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("no result in params")
	}
	var slot int64
	if ctx, ok := res["context"].(map[string]interface{}); ok {
		if s, ok := ctx["slot"].(float64); ok {
			slot = int64(s)
		}
	}
	val, hasVal := res["value"].(map[string]interface{})
	if !hasVal {
		c.log.Error("No value in account result")
		return fmt.Errorf("no value in account result")
	}
	pubkey := ""
	if p, ok := res["pubkey"].(string); ok {
		pubkey = p
	} else if p2, ok := val["pubkey"].(string); ok {
		pubkey = p2
	}
	accountObj := val
	if accRaw, ok := val["account"]; ok {
		if accRaw, ok := accRaw.(map[string]interface{}); ok {
			accountObj = accRaw
		}
	}
	lamports := int64(0)
	if lp, ok := accountObj["lamports"].(float64); ok {
		lamports = int64(lp)
	}
	owner := ""
	if o, ok := accountObj["owner"].(string); ok {
		owner = o
	}
	exec := false
	if e, ok := val["executable"].(bool); ok {
		exec = e
	}
	var dataBytes []byte
	if d, ok := accountObj["data"]; ok {
		switch dt := d.(type) {
		case []interface{}:
			if len(dt) > 0 {
				if s, ok := dt[0].(string); ok && s != "" {
					sTrim := strings.TrimSpace(s)

					if b, err := base64.StdEncoding.DecodeString(sTrim); err == nil {
						dataBytes = b
					} else {
						var tmp string
						if err2 := json.Unmarshal([]byte(sTrim), &tmp); err2 != nil {
							if b2, err3 := base64.StdEncoding.DecodeString(strings.TrimSpace(tmp)); err3 != nil {
								dataBytes = b2
							}
						}
					}
				}
			}
		case string:
			strim := strings.TrimSpace(dt)
			b, err := base64.StdEncoding.DecodeString(dt)
			if err == nil {
				dataBytes = b
			} else {
				var tmp string
				if err2 := json.Unmarshal([]byte(strim), &tmp); err2 != nil {
					if b2, err3 := base64.StdEncoding.DecodeString(strings.TrimSpace(tmp)); err3 != nil {
						dataBytes = b2
					}
				}
			}
		default:
			c.log.Error("Parse and Save Account: unexpected data type", zap.Any("data type:", dt))
		}

	}

	c.log.Info("Data", zap.Any("data: ", dataBytes))
	acDTO := &dto.AccountChangeDTO{
		Pubkey:     pubkey,
		Lamports:   lamports,
		Owner:      owner,
		Executable: exec,
		Data:       dataBytes,
		Slot:       slot,
		RawID:      rawID,
	}
	if err := acDTO.Validate(); err != nil {
		c.log.Error("AccountChangeDTO validation failed", zap.Any("errors", validate.FormatValidationError(err)))
		// cập nhật BaseNotification (nếu muốn) hoặc return
		return fmt.Errorf("invalid account change dto: %w", err)
	}
	acc := mapper.AccountChangeDTOToEntity(acDTO)
	if err := c.repo.SaveAccountChange(acc); err != nil {
		c.log.Error("parseAndSaveAccount SaveAccountChange error: " + err.Error())
		return err
	}
	c.log.Info("[End] Save Account Change successfully")
	return nil
}

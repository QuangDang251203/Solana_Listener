package rpc

import (
	"fmt"
	"regexp"
	"strings"

	"SolanaListener/internal/dto"
	"SolanaListener/internal/mapper"
	"SolanaListener/internal/validate"

	"go.uber.org/zap"
)

var reProgram = regexp.MustCompile(`^Program\s+([1-9A-HJ-NP-Za-km-z]+)`)

func (c *RPCClient) parseAndSaveLogs(params map[string]interface{}, rawID uint) error {
	c.log.Info("[Begin] Parse and save Log", zap.Any("params", params))
	res, ok := params["result"].(map[string]interface{})
	if !ok {
		c.log.Error("No result in logs param")
		return fmt.Errorf("no result in logs params")
	}
	var slot int64
	if ctx, ok := res["context"].(map[string]interface{}); ok {
		if s, ok := ctx["slot"].(float64); ok {
			slot = int64(s)
		}
	}
	val, hasVal := res["value"].(map[string]interface{})
	if !hasVal {
		c.log.Error("No value in logs result")
		return fmt.Errorf("no value in logs result")
	}
	sig := ""
	if s, ok := val["signature"].(string); ok {
		sig = s
	}
	logArr := []string{}
	if logsI, ok := val["logs"].([]interface{}); ok {
		for _, li := range logsI {
			if s, ok := li.(string); ok {
				logArr = append(logArr, s)
			}
		}
	}
	programID := ""
	for i := 0; i < len(logArr) && i < 6; i++ {
		line := strings.TrimSpace(logArr[i])
		if m := reProgram.FindStringSubmatch(line); len(m) >= 2 {
			programID = m[1]
			break
		}
	}
	plDTO := &dto.ProgramLogDTO{
		Signature: sig,
		ProgramID: programID,
		Logs:      logArr,
		Slot:      slot,
		RawID:     rawID,
	}
	if err := plDTO.Validate(); err != nil {
		c.log.Error("ProgramLog validation failed", zap.Any("errors", validate.FormatValidationError(err)))
		// cập nhật BaseNotification (nếu muốn) hoặc return
		return fmt.Errorf("invalid program log dto: %w", err)

	}
	pl, err := mapper.ProgramLogDTOToEntity(plDTO)
	if err != nil {
		c.log.Error("ProgramLogDTOToEntity error: " + err.Error())
		return err
	}
	if err := c.repo.SaveProgramLog(pl); err != nil {
		c.log.Error("parseAndSaveLogs SaveProgramLog error: " + err.Error())
		return err
	}
	c.log.Info("[End] Save Log successfully")
	return nil
}

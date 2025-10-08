package rpc

import (
	"encoding/json"
	"fmt"

	model "SolanaListener/internal/model"
)

func (c *RPCClient) parseAndSaveSignature(params map[string]interface{}, rawID uint) error {
	res, ok := params["result"].(map[string]interface{})
	if !ok {
		c.log.Error("No result in signature params")
		return fmt.Errorf("no result in signature params")
	}
	var slot *int64
	if ctx, ok := res["context"].(map[string]interface{}); ok {
		if s, ok := ctx["slot"].(float64); ok {
			si := int64(s)
			slot = &si
		}
	}
	val, hasVal := res["value"].(map[string]interface{})
	if !hasVal {
		val = map[string]interface{}{}
	}
	sig := ""
	if s, ok := res["signature"].(string); ok {
		sig = s
	}
	errRaw := json.RawMessage(nil)
	if e, ok := val["err"]; ok {
		b, _ := json.Marshal(e)
		errRaw = json.RawMessage(b)
	}
	ss := &model.SignatureStatus{
		Signature: sig,
		Confirmed: false,
		Finalized: false,
		Err:       errRaw,
		Slot:      slot,
		RawID:     rawID,
	}
	if err := c.repo.SaveSignatureStatus(ss); err != nil {
		c.log.Error("parseAndSaveSignature SaveSignatureStatus error: " + err.Error())
		return err
	}
	c.log.Info("[End] Save Signature status successfully")
	return nil
}

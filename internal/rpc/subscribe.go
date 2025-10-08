package rpc

import (
	"go.uber.org/zap"
)

// wrapper methods to subscribe to different RPC notifications
func (c *RPCClient) SubscribeAccount(pubkey string, commitment string, encoding string) error {
	params := []interface{}{pubkey, map[string]interface{}{"commitment": commitment, "encoding": encoding}}
	id, err := c.sendRawRequest("accountSubscribe", params, "account")
	if err != nil {
		c.log.Error("accountSubscribe failed", zap.Error(err))
		return err
	}
	c.log.Info("Sent accountSubscribe request", zap.Uint64("req_id", id), zap.String("pubkey", pubkey))
	return nil
}

func (c *RPCClient) SubscribeProgram(programID string, commitment string, encoding string) error {
	// dual logging: zap và stdout để loại trừ vấn đề logger global
	c.log.Info("[Begin] SubscribeProgram with programID " + programID)

	params := []interface{}{programID, map[string]interface{}{"commitment": commitment, "encoding": encoding}}
	id, err := c.sendRawRequest("programSubscribe", params, "program")
	if err != nil {
		c.log.Error("SubscribeProgram sendRawRequest failed", zap.Error(err))
		return err
	}
	c.log.Info("SubscribeProgram request sent", zap.Uint64("req_id", id))
	return nil
}
func (c *RPCClient) SubscribeLogs(filter interface{}, commitment string) error {
	params := []interface{}{filter, map[string]interface{}{"commitment": commitment}}
	_, err := c.sendRawRequest("logsSubscribe", params, "logs")
	return err
}

func (c *RPCClient) SubscribeSignature(sig string, commitment string) error {
	params := []interface{}{sig, map[string]interface{}{"commitment": commitment}}
	_, err := c.sendRawRequest("signatureSubscribe", params, "signature")
	return err
}

func (c *RPCClient) SubscribeSlot() error {
	_, err := c.sendRawRequest("slotSubscribe", []interface{}{}, "slot")
	return err
}

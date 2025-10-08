package rpc

import (
	"fmt"
	"time"

	"go.uber.org/zap"
)

// sendRawRequest: improved version
// - set mapping before sending to avoid race if server replies quickly
// - serialize writes using writeMu
// - simple retry + reconnect logic
// - cleans up mapping if all retries fail

func (c *RPCClient) sendRawRequest(method string, params interface{}, reqType string) (uint64, error) {
	// ensure connection
	c.log.Info("[Begin] Send raw request", zap.String("method", method), zap.Any("params", params))

	if err := c.EnsureConnected(); err != nil {
		c.log.Error("EnsureConnected in sendRawRequest failed", zap.Error(err))
		return 0, err
	}

	id := c.nextReqID()
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	}

	// set mapping BEFORE sending so readLoop can map replies that arrive fast
	if reqType != "" {
		c.mapMu.Lock()
		c.reqIDToRequestType[id] = reqType
		c.mapMu.Unlock()
	}

	const maxRetries = 2
	baseDelay := 150 * time.Millisecond
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// ensure we have a live conn reference
		if err := c.EnsureConnected(); err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * baseDelay)
			continue
		}

		// serialize writes
		c.writeMu.Lock()
		c.connMu.Lock()
		conn := c.conn
		c.connMu.Unlock()

		if conn == nil {
			c.writeMu.Unlock()
			lastErr = fmt.Errorf("no connection")
			time.Sleep(time.Duration(attempt+1) * baseDelay)
			continue
		}

		if err := conn.WriteJSON(req); err != nil {
			c.writeMu.Unlock()
			// write failed: close conn and retry
			c.connMu.Lock()
			if c.conn != nil {
				_ = c.conn.Close()
				c.conn = nil
			}
			c.connMu.Unlock()
			lastErr = err
			c.log.Error("WriteJSON error", zap.Error(err), zap.Int("attempt", attempt))
			// backoff
			time.Sleep(time.Duration(attempt+1) * baseDelay)
			continue
		}
		c.log.Info("sendRawRequest wrote", zap.Uint64("req_id", id), zap.String("method", method))

		// success
		c.writeMu.Unlock()
		return id, nil
	}

	// all retries failed — cleanup mapping
	if reqType != "" {
		c.mapMu.Lock()
		delete(c.reqIDToRequestType, id)
		c.mapMu.Unlock()
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("sendRawRequest failed")
	}
	return 0, lastErr
}

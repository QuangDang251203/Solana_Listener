package rpc

import (
	"net/url"
	"sync"
	"sync/atomic"

	repo "SolanaListener/internal/repo"
	"SolanaListener/log"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// RPCClient keeps WS connection and subscription mappings
type RPCClient struct {
	wsURL string
	conn  *websocket.Conn

	// counters and mutexes
	reqIDCounter uint64
	connMu       sync.Mutex // protects conn
	writeMu      sync.Mutex // serialize websocket writes (gorilla requirement)
	mapMu        sync.Mutex // protect reqIDToRequestType & subIDToType maps

	// mappings
	reqIDToRequestType map[uint64]string // our reqID -> request type
	subIDToType        map[int64]string  // server subscription id -> request type

	repo    *repo.SolanaRepository
	closeCh chan struct{}
	log     *log.LoggerZap
}

func NewRPCClient(wsURL string, r *repo.SolanaRepository, l *log.LoggerZap) *RPCClient {
	return &RPCClient{
		wsURL:              wsURL,
		reqIDToRequestType: make(map[uint64]string),
		subIDToType:        make(map[int64]string),
		repo:               r,
		closeCh:            make(chan struct{}),
		log:                l,
	}
}

// EnsureConnected establishes websocket connection if not present
func (c *RPCClient) EnsureConnected() error {
	c.connMu.Lock()
	defer c.connMu.Unlock()
	if c.conn != nil {
		return nil
	}
	u, err := url.Parse(c.wsURL)
	if err != nil {
		c.log.Error("EnsureConnected: invalid url", zap.Error(err))
		return err
	}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		c.log.Error("EnsureConnected: dial error", zap.Error(err))
		return err
	}
	c.conn = conn
	c.log.Info("EnsureConnected: websocket connected", zap.String("url", c.wsURL))
	return nil
}

func (c *RPCClient) nextReqID() uint64 {
	return atomic.AddUint64(&c.reqIDCounter, 1)
}

// Close gracefully closes the client
func (c *RPCClient) Close() {
	close(c.closeCh)
	c.connMu.Lock()
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
	c.connMu.Unlock()
}

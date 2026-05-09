package websocket

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	IP     string
	mu     sync.Mutex
	logger *zap.Logger
}

func NewClient(hub *Hub, conn *websocket.Conn, logger *zap.Logger) *Client {
	return &Client{
		hub:    hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		logger: logger,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				c.logger.Error("websocket read error", zap.Error(err))
			}
			break
		}

		var base BaseMessage
		if err := json.Unmarshal(message, &base); err != nil {
			c.logger.Error("invalid message format", zap.Error(err))
			continue
		}

		switch base.Type {
		case TypeRegister:
			var reg RegisterMessage
			if err := json.Unmarshal(message, &reg); err == nil && reg.IP != "" {
				c.IP = reg.IP
				c.hub.Register <- c
				c.logger.Info("client registered", zap.String("ip", reg.IP))
			}
		case TypeResult:
			var result ResultMessage
			if err := json.Unmarshal(message, &result); err == nil {
				c.hub.Results <- result
			}
		case TypePing:
			pong, _ := json.Marshal(BaseMessage{Type: TypePong})
			c.Send(pong)
		}
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) Send(message []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case c.send <- message:
	default:
		c.logger.Warn("client send buffer full", zap.String("ip", c.IP))
	}
}

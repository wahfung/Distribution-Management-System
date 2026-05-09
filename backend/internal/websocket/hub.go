package websocket

import (
	"encoding/json"
	"sync"

	"go.uber.org/zap"
)

type Hub struct {
	clients    map[string]*Client // key: IP
	Register   chan *Client
	Unregister chan *Client
	Results    chan ResultMessage
	mu         sync.RWMutex
	logger     *zap.Logger
}

func NewHub(logger *zap.Logger) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Results:    make(chan ResultMessage, 256),
		logger:     logger,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			if old, ok := h.clients[client.IP]; ok {
				close(old.send)
			}
			h.clients[client.IP] = client
			h.mu.Unlock()
			h.logger.Info("client connected", zap.String("ip", client.IP))

		case client := <-h.Unregister:
			h.mu.Lock()
			if existing, ok := h.clients[client.IP]; ok && existing == client {
				delete(h.clients, client.IP)
				close(client.send)
			}
			h.mu.Unlock()
			h.logger.Info("client disconnected", zap.String("ip", client.IP))
		}
	}
}

func (h *Hub) SendToIP(ip string, msg interface{}) bool {
	h.mu.RLock()
	client, ok := h.clients[ip]
	h.mu.RUnlock()

	if !ok {
		return false
	}

	data, err := json.Marshal(msg)
	if err != nil {
		h.logger.Error("marshal message failed", zap.Error(err))
		return false
	}

	client.Send(data)
	return true
}

func (h *Hub) IsOnline(ip string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[ip]
	return ok
}

func (h *Hub) OnlineIPs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ips := make([]string, 0, len(h.clients))
	for ip := range h.clients {
		ips = append(ips, ip)
	}
	return ips
}

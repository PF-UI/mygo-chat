package ws

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"mygo/internal/chat"
)

type Hub struct {
	log        *log.Logger
	chat       *chat.Service
	register   chan *Client
	unregister chan *Client
	clients    map[string]*Client
	rooms      map[string]map[string]*Client
	mu         sync.RWMutex
}

func NewHub(chatSvc *chat.Service, logger *log.Logger) *Hub {
	return &Hub{
		log:        logger,
		chat:       chatSvc,
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
		rooms:      make(map[string]map[string]*Client),
	}
}

func (h *Hub) Register(c *Client) {
	h.register <- c
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case c := <-h.register:
			h.clients[c.ID] = c
			h.log.Printf("client %s connected", c.ID)
		case c := <-h.unregister:
			h.removeClient(c)
		}
	}
}

func (h *Hub) removeClient(c *Client) {
	delete(h.clients, c.ID)
	for room := range c.rooms {
		conns := h.rooms[room]
		if conns != nil {
			delete(conns, c.ID)
			if len(conns) == 0 {
				delete(h.rooms, room)
			}
		}
	}
	close(c.send)
	h.log.Printf("client %s disconnected", c.ID)
}

func (h *Hub) JoinRoom(room string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[room]; !ok {
		h.rooms[room] = make(map[string]*Client)
	}
	h.rooms[room][c.ID] = c
	c.rooms[room] = struct{}{}
}

func (h *Hub) DispatchMessage(msg *chat.Message) {
	if msg == nil {
		return
	}
	data := encodeEvent("message", msg)
	h.deliver(msg.RoomID, data)
}

func (h *Hub) DispatchReceipt(rc *chat.ReadReceipt) {
	if rc == nil {
		return
	}
	data := encodeEvent("receipt", rc)
	h.deliver(rc.RoomID, data)
}

func (h *Hub) deliver(room string, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, client := range h.rooms[room] {
		select {
		case client.send <- payload:
		default:
			go client.Close()
		}
	}
}

func encodeEvent(event string, payload any) []byte {
	data, _ := json.Marshal(map[string]any{
		"type":    event,
		"payload": payload,
	})
	return data
}


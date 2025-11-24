package ws

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"mygo/internal/chat"
)

type Client struct {
	ID   string
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	rooms map[string]struct{}
	once sync.Once
}

func NewClient(id string, hub *Hub, conn *websocket.Conn) *Client {
	return &Client{
		ID:    id,
		hub:   hub,
		conn:  conn,
		send:  make(chan []byte, 256),
		rooms: make(map[string]struct{}),
	}
}

func (c *Client) Read(ctx context.Context) {
	defer c.Close()
	for {
		_, payload, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var msg inboundMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			continue
		}
		switch msg.Type {
		case "join":
			c.hub.JoinRoom(msg.RoomID, c)
			c.send <- encodeEvent("joined", map[string]string{"room_id": msg.RoomID})
		case "message":
			c.hub.chat.Send(ctx, &chat.Message{
				RoomID:   msg.RoomID,
				SenderID: c.ID,
				Content:  msg.Content,
				Type:     msg.MsgType,
				FileURL:  msg.FileURL,
			})
		case "read":
			c.hub.chat.Read(ctx, &chat.ReadReceipt{
				RoomID:    msg.RoomID,
				MessageID: msg.MessageID,
				ReaderID:  c.ID,
			})
		}
	}
}

func (c *Client) Write(ctx context.Context) {
	ticker := time.NewTicker(25 * time.Second)
	defer func() {
		ticker.Stop()
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) Close() {
	c.once.Do(func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	})
}

type inboundMessage struct {
	Type      string `json:"type"`
	RoomID    string `json:"room_id"`
	Content   string `json:"content"`
	MsgType   string `json:"msg_type"`
	MessageID string `json:"message_id"`
	FileURL   string `json:"file_url"`
}


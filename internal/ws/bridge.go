package ws

import (
	"context"
	"encoding/json"
	"log"

	"github.com/redis/go-redis/v9"

	"mygo/internal/chat"
)

// Bridge 将 Redis Pub/Sub 消息转交给本地 Hub。
func Bridge(ctx context.Context, client *redis.Client, hub *Hub, logger *log.Logger) {
	sub := client.Subscribe(ctx, MessageChannel, ReceiptChannel)
	ch := sub.Channel()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-ch:
				switch msg.Channel {
				case MessageChannel:
					var payload chat.Message
					if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
						logger.Printf("decode message: %v", err)
						continue
					}
					hub.DispatchMessage(&payload)
				case ReceiptChannel:
					var payload chat.ReadReceipt
					if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
						logger.Printf("decode receipt: %v", err)
						continue
					}
					hub.DispatchReceipt(&payload)
				}
			}
		}
	}()
}


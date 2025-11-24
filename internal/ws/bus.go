package ws

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"

	"mygo/internal/chat"
)

const (
	MessageChannel = "chat:room"
	ReceiptChannel = "chat:receipt"
	PresenceChannel = "chat:presence"
)

// RedisBus 实现 chat.Bus，负责消息跨节点广播。
type RedisBus struct {
	client *redis.Client
}

func NewRedisBus(client *redis.Client) *RedisBus {
	return &RedisBus{client: client}
}

func (b *RedisBus) PublishMessage(ctx context.Context, msg *chat.Message) error {
	return b.publish(ctx, MessageChannel, msg)
}

func (b *RedisBus) PublishReceipt(ctx context.Context, receipt *chat.ReadReceipt) error {
	return b.publish(ctx, ReceiptChannel, receipt)
}

func (b *RedisBus) publish(ctx context.Context, channel string, payload any) error {
	if b.client == nil {
		return fmt.Errorf("redis client not set")
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return b.client.Publish(ctx, channel, data).Err()
}


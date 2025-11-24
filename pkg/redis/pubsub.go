package redis

import (
	"context"
	"encoding/json"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// Publisher 简化 Pub/Sub 发布能力。
type Publisher struct {
	client *goredis.Client
}

func NewPublisher(client *goredis.Client) *Publisher {
	return &Publisher{client: client}
}

func (p *Publisher) PublishJSON(ctx context.Context, channel string, payload any) error {
	if p == nil || p.client == nil {
		return fmt.Errorf("publisher not initialized")
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return p.client.Publish(ctx, channel, data).Err()
}

// SubscribeJSON 订阅并反序列化。
func SubscribeJSON[T any](ctx context.Context, client *goredis.Client, channel string, handler func(*T)) error {
	sub := client.Subscribe(ctx, channel)
	ch := sub.Channel()
	for {
		select {
		case msg := <-ch:
			var payload T
			if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
				continue
			}
			handler(&payload)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}


package chat

import (
	"context"
	"fmt"
	"time"
)

// Repository 定义消息持久化需求。
type Repository interface {
	SaveMessage(ctx context.Context, msg *Message) error
	ListMessages(ctx context.Context, roomID string, limit int) ([]*Message, error)
	SaveReceipt(ctx context.Context, receipt *ReadReceipt) error
}

// Bus 用于向集群广播消息。
type Bus interface {
	PublishMessage(ctx context.Context, msg *Message) error
	PublishReceipt(ctx context.Context, receipt *ReadReceipt) error
}

// Service 聚合消息、回执、广播逻辑。
type Service struct {
	repo Repository
	bus  Bus
}

func NewService(repo Repository, bus Bus) *Service {
	return &Service{repo: repo, bus: bus}
}

func (s *Service) Send(ctx context.Context, msg *Message) error {
	if msg.ID == "" {
		msg.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	if err := s.repo.SaveMessage(ctx, msg); err != nil {
		return err
	}
	return s.bus.PublishMessage(ctx, msg)
}

func (s *Service) List(ctx context.Context, roomID string, limit int) ([]*Message, error) {
	return s.repo.ListMessages(ctx, roomID, limit)
}

func (s *Service) Read(ctx context.Context, receipt *ReadReceipt) error {
	if receipt.ReadAt.IsZero() {
		receipt.ReadAt = time.Now()
	}
	if err := s.repo.SaveReceipt(ctx, receipt); err != nil {
		return err
	}
	return s.bus.PublishReceipt(ctx, receipt)
}


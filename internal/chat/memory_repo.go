package chat

import (
	"context"
	"sync"
)

// MemoryRepository 提供开发阶段的内存实现。
type MemoryRepository struct {
	mu        sync.RWMutex
	messages  map[string][]*Message
	receipts  map[string][]*ReadReceipt
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		messages: make(map[string][]*Message),
		receipts: make(map[string][]*ReadReceipt),
	}
}

func (r *MemoryRepository) SaveMessage(_ context.Context, msg *Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages[msg.RoomID] = append(r.messages[msg.RoomID], msg)
	return nil
}

func (r *MemoryRepository) ListMessages(_ context.Context, roomID string, limit int) ([]*Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	msgs := r.messages[roomID]
	if limit <= 0 || len(msgs) <= limit {
		return append([]*Message(nil), msgs...), nil
	}
	return append([]*Message(nil), msgs[len(msgs)-limit:]...), nil
}

func (r *MemoryRepository) SaveReceipt(_ context.Context, rc *ReadReceipt) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.receipts[rc.MessageID] = append(r.receipts[rc.MessageID], rc)
	return nil
}


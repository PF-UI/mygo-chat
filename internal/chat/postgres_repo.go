package chat

import (
	"context"
	"database/sql"
)

// PostgresRepository 使用 PostgreSQL 存储消息与回执。
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) SaveMessage(ctx context.Context, msg *Message) error {
	const q = `
		INSERT INTO messages(id, room_id, sender_id, content, type, file_url, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (id) DO UPDATE SET
			room_id = EXCLUDED.room_id,
			content = EXCLUDED.content,
			type = EXCLUDED.type,
			file_url = EXCLUDED.file_url
	`
	_, err := r.db.ExecContext(ctx, q, msg.ID, msg.RoomID, msg.SenderID, msg.Content, msg.Type, msg.FileURL, msg.CreatedAt)
	return err
}

func (r *PostgresRepository) ListMessages(ctx context.Context, roomID string, limit int) ([]*Message, error) {
	if limit <= 0 {
		limit = 50
	}
	const q = `
		SELECT id, room_id, sender_id, content, type, file_url, created_at
		FROM messages
		WHERE room_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := r.db.QueryContext(ctx, q, roomID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*Message
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.RoomID, &msg.SenderID, &msg.Content, &msg.Type, &msg.FileURL, &msg.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, &msg)
	}
	// 反转为正序
	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}
	return res, rows.Err()
}

func (r *PostgresRepository) SaveReceipt(ctx context.Context, receipt *ReadReceipt) error {
	const q = `
		INSERT INTO read_receipts(message_id, room_id, reader_id, read_at)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (message_id, reader_id) DO UPDATE SET
			read_at = EXCLUDED.read_at
	`
	_, err := r.db.ExecContext(ctx, q, receipt.MessageID, receipt.RoomID, receipt.ReaderID, receipt.ReadAt)
	return err
}

package chat

import (
	"context"
	"database/sql"
)

// MySQLRepository 使用 MySQL 持久化消息与回执。
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) SaveMessage(ctx context.Context, msg *Message) error {
	const q = `
		INSERT INTO messages(id, room_id, sender_id, content, type, file_url, created_at)
		VALUES (?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			room_id = VALUES(room_id),
			content = VALUES(content),
			type    = VALUES(type),
			file_url = VALUES(file_url),
			created_at = VALUES(created_at)
	`
	_, err := r.db.ExecContext(ctx, q, msg.ID, msg.RoomID, msg.SenderID, msg.Content, msg.Type, msg.FileURL, msg.CreatedAt)
	return err
}

func (r *MySQLRepository) ListMessages(ctx context.Context, roomID string, limit int) ([]*Message, error) {
	if limit <= 0 {
		limit = 50
	}
	const q = `
		SELECT id, room_id, sender_id, content, type, file_url, created_at
		FROM messages
		WHERE room_id = ?
		ORDER BY created_at DESC
		LIMIT ?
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
	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}
	return res, rows.Err()
}

func (r *MySQLRepository) SaveReceipt(ctx context.Context, receipt *ReadReceipt) error {
	const q = `
		INSERT INTO read_receipts(message_id, room_id, reader_id, read_at)
		VALUES (?,?,?,?)
		ON DUPLICATE KEY UPDATE
			read_at = VALUES(read_at)
	`
	_, err := r.db.ExecContext(ctx, q, receipt.MessageID, receipt.RoomID, receipt.ReaderID, receipt.ReadAt)
	return err
}

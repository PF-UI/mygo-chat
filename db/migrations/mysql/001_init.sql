CREATE TABLE IF NOT EXISTS messages (
    id        VARCHAR(64) PRIMARY KEY,
    room_id   VARCHAR(128) NOT NULL,
    sender_id VARCHAR(64) NOT NULL,
    content   TEXT NOT NULL,
    type      VARCHAR(16) NOT NULL,
    file_url  TEXT,
    created_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE INDEX IF NOT EXISTS idx_messages_room_created ON messages (room_id, created_at);

CREATE TABLE IF NOT EXISTS read_receipts (
    message_id VARCHAR(64) NOT NULL,
    room_id    VARCHAR(128) NOT NULL,
    reader_id  VARCHAR(64) NOT NULL,
    read_at    DATETIME NOT NULL,
    PRIMARY KEY (message_id, reader_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE INDEX IF NOT EXISTS idx_receipts_room ON read_receipts (room_id);


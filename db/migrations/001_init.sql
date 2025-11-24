CREATE TABLE IF NOT EXISTS messages (
    id        TEXT PRIMARY KEY,
    room_id   TEXT NOT NULL,
    sender_id TEXT NOT NULL,
    content   TEXT NOT NULL,
    type      TEXT NOT NULL,
    file_url  TEXT,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_messages_room_created ON messages (room_id, created_at DESC);

CREATE TABLE IF NOT EXISTS read_receipts (
    message_id TEXT NOT NULL,
    room_id    TEXT NOT NULL,
    reader_id  TEXT NOT NULL,
    read_at    TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (message_id, reader_id)
);

CREATE INDEX IF NOT EXISTS idx_receipts_room ON read_receipts (room_id);


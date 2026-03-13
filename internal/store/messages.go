package store

import (
	"time"
)

type ChatMessage struct {
	ID         string
	RoomID     string
	SenderID   string
	SenderName string
	Body       string
	Timestamp  time.Time
}

func (db *DB) SaveMessage(msg ChatMessage) error {
	_, err := db.conn.Exec(
		"INSERT OR IGNORE INTO messages (id, room_id, sender_id, sender_name, body, timestamp) VALUES (?, ?, ?, ?, ?, ?)",
		msg.ID, msg.RoomID, msg.SenderID, msg.SenderName, msg.Body, msg.Timestamp,
	)
	return err
}

func (db *DB) GetMessages(roomID string, limit int) ([]ChatMessage, error) {
	rows, err := db.conn.Query(
		"SELECT id, room_id, sender_id, sender_name, body, timestamp FROM messages WHERE room_id = ? ORDER BY timestamp DESC LIMIT ?",
		roomID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []ChatMessage
	for rows.Next() {
		var m ChatMessage
		if err := rows.Scan(&m.ID, &m.RoomID, &m.SenderID, &m.SenderName, &m.Body, &m.Timestamp); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}

	// Reverse to chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

package protocol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type MsgType string

const (
	// UDP discovery
	MsgHeartbeat MsgType = "heartbeat"
	MsgJoin      MsgType = "join"
	MsgLeave     MsgType = "leave"

	// TCP chat
	MsgChat      MsgType = "chat"
	MsgRoomInvite MsgType = "room_invite"
	MsgRoomJoin  MsgType = "room_join"
	MsgRoomLeave MsgType = "room_leave"
)

type Message struct {
	Type       MsgType   `json:"type"`
	ID         string    `json:"id,omitempty"`
	RoomID     string    `json:"room_id,omitempty"`
	RoomName   string    `json:"room_name,omitempty"`
	SenderID   string    `json:"sender_id"`
	SenderName string    `json:"sender_name"`
	Body       string    `json:"body,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
	IP         string    `json:"ip,omitempty"`
	TCPPort    int       `json:"tcp_port,omitempty"`
	Rooms      []string  `json:"rooms,omitempty"`
}

// WriteFrame writes a length-prefixed JSON message to a writer.
func WriteFrame(w io.Writer, msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	length := uint32(len(data))
	if err := binary.Write(w, binary.BigEndian, length); err != nil {
		return fmt.Errorf("write length: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}
	return nil
}

// ReadFrame reads a length-prefixed JSON message from a reader.
func ReadFrame(r io.Reader) (*Message, error) {
	var length uint32
	if err := binary.Read(r, binary.BigEndian, &length); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}
	if length > MaxMessageSize {
		return nil, fmt.Errorf("message too large: %d", length)
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, fmt.Errorf("read payload: %w", err)
	}
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	return &msg, nil
}

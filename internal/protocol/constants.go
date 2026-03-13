package protocol

import "time"

const (
	UDPPort          = 9876
	DefaultTCPPort   = 9877
	HeartbeatInterval = 3 * time.Second
	PeerTTL          = 10 * time.Second
	MaxMessageSize   = 64 * 1024

	GeneralRoomID   = "00000000-0000-0000-0000-000000000000"
	GeneralRoomName = "#general"
)

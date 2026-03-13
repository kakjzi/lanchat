package network

import (
	"encoding/base64"
	"fmt"
	"net"
	"time"

	"github.com/kakjzi/lanchat/internal/crypto"
	"github.com/kakjzi/lanchat/internal/protocol"
)

type Client struct {
	registry *PeerRegistry
	suite    *crypto.Suite
}

func NewClient(registry *PeerRegistry, suite *crypto.Suite) *Client {
	return &Client{
		registry: registry,
		suite:    suite,
	}
}

// SendToRoom sends a message to all peers in the room.
func (c *Client) SendToRoom(msg *protocol.Message) error {
	peers := c.registry.PeersInRoom(msg.RoomID)
	if len(peers) == 0 {
		return nil
	}

	// Encrypt the message body
	encrypted, err := c.suite.Encrypt([]byte(msg.Body))
	if err != nil {
		return fmt.Errorf("encrypt: %w", err)
	}

	// Create a copy with encrypted body (base64-encoded for JSON safety)
	encMsg := *msg
	encMsg.Body = base64.StdEncoding.EncodeToString(encrypted)

	var lastErr error
	for _, peer := range peers {
		if err := c.sendToPeer(peer, &encMsg); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func (c *Client) sendToPeer(peer Peer, msg *protocol.Message) error {
	addr := net.JoinHostPort(peer.IP, fmt.Sprintf("%d", peer.TCPPort))
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	defer conn.Close()

	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return protocol.WriteFrame(conn, msg)
}

// SendToPeerDirect sends a message directly to a specific peer (for invites etc).
func (c *Client) SendToPeerDirect(peerID string, msg *protocol.Message) error {
	peer, ok := c.registry.Get(peerID)
	if !ok {
		return fmt.Errorf("peer %s not found", peerID)
	}
	return c.sendToPeer(peer, msg)
}

package network

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/kakjzi/lanchat/internal/crypto"
	"github.com/kakjzi/lanchat/internal/protocol"
	"github.com/kakjzi/lanchat/pkg/util"
)

type Discovery struct {
	userID   string
	username string
	tcpPort  int
	rooms    func() []string // dynamic room list
	registry *PeerRegistry
	events   chan<- PeerEvent
	suite    *crypto.Suite
}

func NewDiscovery(userID, username string, tcpPort int, rooms func() []string, registry *PeerRegistry, events chan<- PeerEvent, suite *crypto.Suite) *Discovery {
	return &Discovery{
		userID:   userID,
		username: username,
		tcpPort:  tcpPort,
		rooms:    rooms,
		registry: registry,
		events:   events,
		suite:    suite,
	}
}

func (d *Discovery) Start(ctx context.Context) error {
	go d.sendLoop(ctx)
	go d.recvLoop(ctx)
	go d.evictLoop(ctx)
	return nil
}

func (d *Discovery) sendLoop(ctx context.Context) {
	broadcastAddr, err := util.BroadcastAddr()
	if err != nil {
		log.Printf("broadcast addr: %v", err)
		return
	}
	localIP, err := util.LocalIP()
	if err != nil {
		log.Printf("local ip: %v", err)
		return
	}

	dst := &net.UDPAddr{IP: broadcastAddr, Port: protocol.UDPPort}
	conn, err := net.DialUDP("udp4", nil, dst)
	if err != nil {
		log.Printf("dial udp: %v", err)
		return
	}
	defer conn.Close()

	send := func(msgType protocol.MsgType) {
		msg := protocol.Message{
			Type:       msgType,
			SenderID:   d.userID,
			SenderName: d.username,
			IP:         localIP.String(),
			TCPPort:    d.tcpPort,
			Rooms:      d.rooms(),
			Timestamp:  time.Now(),
		}
		data, _ := json.Marshal(msg)
		// Sign the data so only peers with the same key can verify
		sig := d.suite.Sign(data)
		packet := append(sig, data...)
		conn.Write(packet)
	}

	// Send initial join
	send(protocol.MsgJoin)

	ticker := time.NewTicker(protocol.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			send(protocol.MsgLeave)
			return
		case <-ticker.C:
			send(protocol.MsgHeartbeat)
		}
	}
}

func (d *Discovery) recvLoop(ctx context.Context) {
	addr := &net.UDPAddr{Port: protocol.UDPPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		log.Printf("listen udp: %v", err)
		return
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	buf := make([]byte, 4096)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}
		// Minimum: 32 bytes HMAC + some JSON
		if n < 33 {
			continue
		}
		sig := buf[:32]
		data := buf[32:n]

		// Verify signature — rejects peers without the team key
		if !d.suite.Verify(data, sig) {
			continue
		}

		var msg protocol.Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.SenderID == d.userID {
			continue
		}

		switch msg.Type {
		case protocol.MsgHeartbeat, protocol.MsgJoin:
			peer := Peer{
				ID:       msg.SenderID,
				Username: msg.SenderName,
				IP:       msg.IP,
				TCPPort:  msg.TCPPort,
				Rooms:    msg.Rooms,
			}
			isNew := d.registry.Update(peer)
			if isNew {
				d.events <- PeerEvent{Type: "joined", Peer: peer}
			} else {
				d.events <- PeerEvent{Type: "updated", Peer: peer}
			}
		case protocol.MsgLeave:
			if p, ok := d.registry.Get(msg.SenderID); ok {
				d.registry.Remove(msg.SenderID)
				d.events <- PeerEvent{Type: "left", Peer: p}
			}
		}
	}
}

func (d *Discovery) evictLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			evicted := d.registry.EvictStale()
			for _, p := range evicted {
				d.events <- PeerEvent{Type: "left", Peer: p}
			}
		}
	}
}

// SendLeave sends an immediate leave notification (called on shutdown).
func (d *Discovery) SendLeave() {
	broadcastAddr, err := util.BroadcastAddr()
	if err != nil {
		return
	}
	dst := &net.UDPAddr{IP: broadcastAddr, Port: protocol.UDPPort}
	conn, err := net.DialUDP("udp4", nil, dst)
	if err != nil {
		return
	}
	defer conn.Close()

	msg := protocol.Message{
		Type:       protocol.MsgLeave,
		SenderID:   d.userID,
		SenderName: d.username,
		Timestamp:  time.Now(),
	}
	data, _ := json.Marshal(msg)
	sig := d.suite.Sign(data)
	packet := append(sig, data...)
	conn.Write(packet)
	_ = fmt.Sprintf("") // avoid unused import
}

package network

import (
	"sync"
	"time"

	"github.com/kakjzi/lanchat/internal/protocol"
)

type Peer struct {
	ID       string
	Username string
	IP       string
	TCPPort  int
	Rooms    []string
	LastSeen time.Time
}

type PeerEvent struct {
	Type string // "joined", "left", "updated"
	Peer Peer
}

type PeerRegistry struct {
	mu    sync.RWMutex
	peers map[string]*Peer
}

func NewPeerRegistry() *PeerRegistry {
	return &PeerRegistry{
		peers: make(map[string]*Peer),
	}
}

func (r *PeerRegistry) Update(p Peer) (isNew bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, exists := r.peers[p.ID]
	p.LastSeen = time.Now()
	r.peers[p.ID] = &p
	return !exists
}

func (r *PeerRegistry) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.peers, id)
}

func (r *PeerRegistry) Get(id string) (Peer, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.peers[id]
	if !ok {
		return Peer{}, false
	}
	return *p, true
}

func (r *PeerRegistry) List() []Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]Peer, 0, len(r.peers))
	for _, p := range r.peers {
		list = append(list, *p)
	}
	return list
}

func (r *PeerRegistry) PeersInRoom(roomID string) []Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []Peer
	for _, p := range r.peers {
		for _, rid := range p.Rooms {
			if rid == roomID {
				list = append(list, *p)
				break
			}
		}
	}
	return list
}

// EvictStale removes peers not seen within the TTL and returns them.
func (r *PeerRegistry) EvictStale() []Peer {
	r.mu.Lock()
	defer r.mu.Unlock()
	var evicted []Peer
	for id, p := range r.peers {
		if time.Since(p.LastSeen) > protocol.PeerTTL {
			evicted = append(evicted, *p)
			delete(r.peers, id)
		}
	}
	return evicted
}

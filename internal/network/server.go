package network

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/kakjzi/lanchat/internal/protocol"
)

type Server struct {
	port     int
	incoming chan<- *protocol.Message
}

func NewServer(port int, incoming chan<- *protocol.Message) *Server {
	return &Server{
		port:     port,
		incoming: incoming,
	}
}

func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("listen tcp: %w", err)
	}

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("accept: %v", err)
				continue
			}
			go s.handleConn(conn)
		}
	}()

	return nil
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	msg, err := protocol.ReadFrame(conn)
	if err != nil {
		return
	}

	// Pass through to TUI for decryption
	s.incoming <- msg
}

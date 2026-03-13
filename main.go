package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/kakjzi/lanchat/internal/config"
	"github.com/kakjzi/lanchat/internal/crypto"
	"github.com/kakjzi/lanchat/internal/network"
	"github.com/kakjzi/lanchat/internal/protocol"
	"github.com/kakjzi/lanchat/internal/store"
	"github.com/kakjzi/lanchat/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
)

func main() {
	// CLI flags (override saved config)
	port := flag.Int("port", 0, "TCP port (default: 9877)")
	name := flag.String("name", "", "Username (skip prompt)")
	flag.Parse()

	// Load or create config from ~/.lanchat/
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	// Apply CLI overrides
	if *port != 0 {
		cfg.TCPPort = *port
	}

	reader := bufio.NewReader(os.Stdin)

	// Open DB
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "DB error: %v\n", err)
		os.Exit(1)
	}

	// Username
	if *name != "" {
		cfg.Username = *name
	} else if cfg.Username == "" {
		fmt.Print("사용자 이름을 입력하세요: ")
		input, _ := reader.ReadString('\n')
		cfg.Username = strings.TrimSpace(input)
		if cfg.Username == "" {
			cfg.Username = "anonymous"
		}
	} else {
		fmt.Printf("Welcome back, %s!\n", cfg.Username)
	}

	// User ID
	if cfg.UserID == "" {
		cfg.UserID = uuid.New().String()
	}

	// Save config (username, user_id persisted for next time)
	cfg.Save()

	// Team key (always prompted, never saved)
	fmt.Print("팀 비밀번호를 입력하세요: ")
	teamKey, _ := reader.ReadString('\n')
	cfg.TeamKey = strings.TrimSpace(teamKey)
	if cfg.TeamKey == "" {
		fmt.Fprintln(os.Stderr, "팀 비밀번호는 필수입니다.")
		os.Exit(1)
	}

	// Derive encryption keys
	suite := crypto.NewSuite(cfg.TeamKey)

	// Ensure general room exists
	db.EnsureGeneralRoom()

	// Create channels
	incomingCh := make(chan *protocol.Message, 100)
	peerEventCh := make(chan network.PeerEvent, 100)

	// Create peer registry
	registry := network.NewPeerRegistry()

	// Room list function for discovery
	roomsFunc := func() []string {
		ids, _ := db.GetRoomIDs()
		return ids
	}

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())

	// Start network
	discovery := network.NewDiscovery(cfg.UserID, cfg.Username, cfg.TCPPort, roomsFunc, registry, peerEventCh, suite)
	if err := discovery.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Discovery error: %v\n", err)
		os.Exit(1)
	}

	server := network.NewServer(cfg.TCPPort, incomingCh)
	if err := server.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}

	client := network.NewClient(registry, suite)

	// Create TUI
	model := tui.NewModel(db, client, registry, suite, cfg.UserID, cfg.Username, incomingCh, peerEventCh)
	p := tea.NewProgram(model, tea.WithAltScreen())

	// Handle OS signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
		discovery.SendLeave()
		db.Close()
		p.Quit()
	}()

	// Run TUI
	if _, err := p.Run(); err != nil {
		cancel()
		fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
		os.Exit(1)
	}

	cancel()
	discovery.SendLeave()
	db.Close()
}

package tui

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/kakjzi/lanchat/internal/crypto"
	"github.com/kakjzi/lanchat/internal/network"
	"github.com/kakjzi/lanchat/internal/protocol"
	"github.com/kakjzi/lanchat/internal/store"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"
)

type pane int

const (
	sidebarPane pane = iota
	chatPane
	inputPane
)

// Messages for tea.Msg
type incomingMsg *protocol.Message
type peerEventMsg network.PeerEvent
type tickMsg time.Time

type Model struct {
	// Dependencies
	db       *store.DB
	client   *network.Client
	registry *network.PeerRegistry
	suite    *crypto.Suite
	userID   string
	username string

	// Channels
	incomingCh <-chan *protocol.Message
	peerCh     <-chan network.PeerEvent

	// TUI state
	activePane  pane
	rooms       []store.Room
	activeRoom  int
	messages    []store.ChatMessage
	viewport    viewport.Model
	input       textinput.Model
	width       int
	height      int
	sidebarW    int

	// Room creation mode
	creatingRoom bool
	roomInput    textinput.Model
}

func NewModel(
	db *store.DB,
	client *network.Client,
	registry *network.PeerRegistry,
	suite *crypto.Suite,
	userID, username string,
	incomingCh <-chan *protocol.Message,
	peerCh <-chan network.PeerEvent,
) Model {
	ti := textinput.New()
	ti.Placeholder = "메시지를 입력하세요..."
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 60

	ri := textinput.New()
	ri.Placeholder = "방 이름 (예: #backend)"
	ri.CharLimit = 30

	vp := viewport.New(60, 20)

	rooms, _ := db.GetJoinedRooms()
	if len(rooms) == 0 {
		rooms = []store.Room{{ID: protocol.GeneralRoomID, Name: protocol.GeneralRoomName}}
	}

	m := Model{
		db:         db,
		client:     client,
		registry:   registry,
		suite:      suite,
		userID:     userID,
		username:   username,
		incomingCh: incomingCh,
		peerCh:     peerCh,
		activePane: inputPane,
		rooms:      rooms,
		viewport:   vp,
		input:      ti,
		roomInput:  ri,
		sidebarW:   22,
	}

	m.loadMessages()
	return m
}

func (m *Model) loadMessages() {
	if len(m.rooms) == 0 {
		return
	}
	roomID := m.rooms[m.activeRoom].ID
	msgs, err := m.db.GetMessages(roomID, 100)
	if err != nil {
		return
	}
	m.messages = msgs
	m.renderChat()
}

func (m *Model) renderChat() {
	var sb strings.Builder
	for _, msg := range m.messages {
		ts := msgTimeStyle.Render(msg.Timestamp.Format("15:04"))
		sender := msgSenderStyle.Render(msg.SenderName)
		if msg.SenderID == "" {
			// System message
			sb.WriteString(systemMsgStyle.Render(msg.Body))
		} else {
			sb.WriteString(fmt.Sprintf("%s %s  %s", ts, sender, msg.Body))
		}
		sb.WriteString("\n")
	}
	m.viewport.SetContent(sb.String())
	m.viewport.GotoBottom()
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.listenIncoming(),
		m.listenPeers(),
	)
}

func (m Model) listenIncoming() tea.Cmd {
	return func() tea.Msg {
		msg := <-m.incomingCh
		return incomingMsg(msg)
	}
}

func (m Model) listenPeers() tea.Cmd {
	return func() tea.Msg {
		ev := <-m.peerCh
		return peerEventMsg(ev)
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle room creation mode
		if m.creatingRoom {
			switch msg.String() {
			case "enter":
				name := m.roomInput.Value()
				if name != "" {
					if !strings.HasPrefix(name, "#") {
						name = "#" + name
					}
					roomID := uuid.New().String()
					m.db.SaveRoom(roomID, name)
					m.rooms, _ = m.db.GetJoinedRooms()
					// Switch to the new room
					for i, r := range m.rooms {
						if r.ID == roomID {
							m.activeRoom = i
							break
						}
					}
					m.loadMessages()
				}
				m.creatingRoom = false
				m.roomInput.SetValue("")
				m.input.Focus()
				return m, nil
			case "esc":
				m.creatingRoom = false
				m.roomInput.SetValue("")
				m.input.Focus()
				return m, nil
			default:
				var cmd tea.Cmd
				m.roomInput, cmd = m.roomInput.Update(msg)
				return m, cmd
			}
		}

		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.activePane = (m.activePane + 1) % 3
			switch m.activePane {
			case inputPane:
				m.input.Focus()
			default:
				m.input.Blur()
			}
			return m, nil
		case "ctrl+n":
			m.creatingRoom = true
			m.roomInput.Focus()
			m.input.Blur()
			return m, textinput.Blink
		case "enter":
			if m.activePane == inputPane && m.input.Value() != "" {
				body := m.input.Value()
				m.input.SetValue("")

				msgID := uuid.New().String()
				now := time.Now()
				roomID := m.rooms[m.activeRoom].ID

				// Save locally
				chatMsg := store.ChatMessage{
					ID:         msgID,
					RoomID:     roomID,
					SenderID:   m.userID,
					SenderName: m.username,
					Body:       body,
					Timestamp:  now,
				}
				m.db.SaveMessage(chatMsg)
				m.messages = append(m.messages, chatMsg)
				m.renderChat()

				// Send to peers
				protoMsg := &protocol.Message{
					Type:       protocol.MsgChat,
					ID:         msgID,
					RoomID:     roomID,
					SenderID:   m.userID,
					SenderName: m.username,
					Body:       body,
					Timestamp:  now,
				}
				go m.client.SendToRoom(protoMsg)

				return m, nil
			}
		case "up", "k":
			if m.activePane == sidebarPane {
				if m.activeRoom > 0 {
					m.activeRoom--
					m.loadMessages()
				}
			} else if m.activePane == chatPane {
				m.viewport.LineUp(1)
			}
			return m, nil
		case "down", "j":
			if m.activePane == sidebarPane {
				if m.activeRoom < len(m.rooms)-1 {
					m.activeRoom++
					m.loadMessages()
				}
			} else if m.activePane == chatPane {
				m.viewport.LineDown(1)
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		chatW := m.width - m.sidebarW - 4
		chatH := m.height - 7
		if chatW < 20 {
			chatW = 20
		}
		if chatH < 5 {
			chatH = 5
		}
		m.viewport.Width = chatW
		m.viewport.Height = chatH
		m.input.Width = chatW - 2
		m.renderChat()
		return m, nil

	case incomingMsg:
		protoMsg := (*protocol.Message)(msg)
		if protoMsg.Type == protocol.MsgChat {
			body := protoMsg.Body
			// Try to decode base64 + decrypt
			if decoded, err := base64.StdEncoding.DecodeString(body); err == nil {
				if decrypted, err := m.suite.Decrypt(decoded); err == nil {
					body = string(decrypted)
				}
			}

			chatMsg := store.ChatMessage{
				ID:         protoMsg.ID,
				RoomID:     protoMsg.RoomID,
				SenderID:   protoMsg.SenderID,
				SenderName: protoMsg.SenderName,
				Body:       body,
				Timestamp:  protoMsg.Timestamp,
			}
			m.db.SaveMessage(chatMsg)

			// If it's the active room, show it
			if len(m.rooms) > 0 && protoMsg.RoomID == m.rooms[m.activeRoom].ID {
				m.messages = append(m.messages, chatMsg)
				m.renderChat()
			}
		} else if protoMsg.Type == protocol.MsgRoomInvite {
			m.db.SaveRoom(protoMsg.RoomID, protoMsg.RoomName)
			m.rooms, _ = m.db.GetJoinedRooms()
		}
		cmds = append(cmds, m.listenIncoming())
		return m, tea.Batch(cmds...)

	case peerEventMsg:
		ev := network.PeerEvent(msg)
		if ev.Type == "joined" || ev.Type == "left" {
			// Add system message to general room
			action := "joined"
			if ev.Type == "left" {
				action = "left"
			}
			sysMsg := store.ChatMessage{
				RoomID:    protocol.GeneralRoomID,
				Body:      fmt.Sprintf("● %s %s the network", ev.Peer.Username, action),
				Timestamp: time.Now(),
			}
			if len(m.rooms) > 0 && m.rooms[m.activeRoom].ID == protocol.GeneralRoomID {
				m.messages = append(m.messages, sysMsg)
				m.renderChat()
			}
		}
		cmds = append(cmds, m.listenPeers())
		return m, tea.Batch(cmds...)
	}

	// Update text input
	if m.activePane == inputPane && !m.creatingRoom {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// === Sidebar ===
	var sidebar strings.Builder

	// Rooms section
	sidebar.WriteString(sidebarTitleStyle.Render("ROOMS"))
	sidebar.WriteString("\n")
	for i, room := range m.rooms {
		if i == m.activeRoom {
			sidebar.WriteString(roomActiveStyle.Render("▸ " + room.Name))
		} else {
			sidebar.WriteString(roomItemStyle.Render("  " + room.Name))
		}
		sidebar.WriteString("\n")
	}

	// Online users section
	sidebar.WriteString("\n")
	peers := m.registry.List()
	sidebar.WriteString(sidebarTitleStyle.Render(fmt.Sprintf("ONLINE (%d)", len(peers)+1)))
	sidebar.WriteString("\n")
	sidebar.WriteString(onlineUserStyle.Render("● " + m.username + " (you)"))
	sidebar.WriteString("\n")
	for _, p := range peers {
		sidebar.WriteString(onlineUserStyle.Render("● " + p.Username))
		sidebar.WriteString("\n")
	}

	sidebarContent := sidebarStyle.
		Width(m.sidebarW).
		Height(m.height - 4).
		Render(sidebar.String())

	// === Chat area ===
	roomName := ""
	if len(m.rooms) > 0 {
		roomName = m.rooms[m.activeRoom].Name
	}
	header := chatHeaderStyle.Render(roomName)

	chatContent := chatBorderStyle.
		Width(m.width - m.sidebarW - 4).
		Render(header + "\n" + m.viewport.View())

	// === Input ===
	var inputContent string
	if m.creatingRoom {
		inputContent = inputActiveStyle.
			Width(m.width - m.sidebarW - 4).
			Render("New room: " + m.roomInput.View())
	} else {
		style := inputBorderStyle
		if m.activePane == inputPane {
			style = inputActiveStyle
		}
		inputContent = style.
			Width(m.width - m.sidebarW - 4).
			Render(m.input.View())
	}

	// === Help bar ===
	help := helpStyle.Render("Tab:navigate  Enter:send  Ctrl+N:new room  Ctrl+C:quit")

	// === Layout ===
	right := lipgloss.JoinVertical(lipgloss.Left, chatContent, inputContent)
	main := lipgloss.JoinHorizontal(lipgloss.Top, sidebarContent, right)

	return lipgloss.JoinVertical(lipgloss.Left, main, help)
}

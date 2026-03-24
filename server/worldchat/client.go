package worldchat

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	maxMessages   = 5
	windowSize    = time.Minute
	maxViolations = 10
)

type Client struct {
	id         uint
	username   string
	conn       *websocket.Conn
	send       chan []byte
	msgCount   int
	windowEnd  time.Time
	isBanned   bool
	violations float64
	mu         sync.Mutex // Protects conn, closed state, isBanned, and violations
	isClosed   bool
}

func (c *Client) IsBanned() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.isBanned
}

func (c *Client) SetBanned(b bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.isBanned = b
}

func (c *Client) GetViolations() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.violations
}

func (c *Client) SetViolations(v float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.violations = v
}

type Hub struct {
	clients        map[*Client]bool
	register       chan *Client
	unregister     chan *Client
	broadcast      chan []byte
	PersistChan    chan Message
	ByUserID       map[uint]*Client
	disconnectUser chan uint
}

type Message struct {
	UserID    uint   `json:"user_id"`
	Sender    string `json:"sender"`
	Text      string `json:"text"`
	Timestamp int64  `json:"timestamp"`
}

const (
	ActionAllow = iota
	ActionWarn
)

func (c *Client) CheckRateLimit() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	if now.After(c.windowEnd) {
		c.resetWindow()
	}
	c.msgCount++

	if c.msgCount > maxMessages {
		return ActionWarn
	}
	return ActionAllow
}

func (c *Client) ResetWindow() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.resetWindow()
}

func (c *Client) resetWindow() {
	c.windowEnd = time.Now().Add(windowSize)
	c.msgCount = 0
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.isClosed {
		return
	}
	c.isClosed = true
	// We do not close c.send here to avoid panics in SendSystemMessage
	// if it tries to send after we unlock.
	// The WriteRoutine will exit via context cancellation or write error.
	c.conn.Close()
}

func (c *Client) SendSystemMessage(text string) {
	sysMsg := Message{
		Sender:    "System",
		UserID:    0, // System ID
		Text:      text,
		Timestamp: time.Now().UnixMilli(),
	}

	data, err := json.Marshal(sysMsg)
	if err != nil {
		log.Println("Error marshalling system message:", err)
		return
	}

	c.mu.Lock()
	if c.isClosed {
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()

	select {
	case c.send <- data:
	default:
		c.Close()
	}
}

// Run handles all Hub operations.
// It runs in a single goroutine, so access to the internal maps (clients, ByUserID)
// is safe and does not require a mutex as long as it is done within this loop.
func (h *Hub) Run() {
	for {
		select {
		// Case I: When new user registers, if already an entry is present in hub, remove it
		case client := <-h.register:

			if old, ok := h.ByUserID[client.id]; ok {
				old.Close() // Safe close
				delete(h.clients, old)
			}
			h.clients[client] = true
			h.ByUserID[client.id] = client

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				if curr, exists := h.ByUserID[client.id]; exists && curr == client {
					delete(h.ByUserID, client.id)
				}
				client.Close() // Safe close
			}
		case msg := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- msg:
				default:
					client.Close() // Safe close for slow consumer
					delete(h.clients, client)
				}
			}

			// Persist loop (optimize: unmarshal once)
			var m Message
			if err := json.Unmarshal(msg, &m); err == nil {
				select {
				case h.PersistChan <- m:
				default:
					log.Println("Persist channel full, dropping message")
				}
			}
		case userID := <-h.disconnectUser:
			if client, ok := h.ByUserID[userID]; ok {
				// Remove user from maps immediately to maintain consistent state
				delete(h.clients, client)
				delete(h.ByUserID, userID)

				// Handle notification and closing asynchronously to avoid blocking the Hub
				go func(c *Client) {
					c.SendSystemMessage("You have been banned")
					time.Sleep(1 * time.Second)
					c.Close()
				}(client)
			}
		}
	}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]bool),

		register:   make(chan *Client),
		unregister: make(chan *Client),

		broadcast: make(chan []byte, 1024),

		PersistChan: make(chan Message, 1024),

		disconnectUser: make(chan uint, 64),

		ByUserID: make(map[uint]*Client),
	}
}

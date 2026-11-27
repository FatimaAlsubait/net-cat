package server

import (
	"fmt"
	"net"
	"sync"
	"time"
)

type Client struct {
	Conn net.Conn
	Name string
}

type Hub struct {
	mu       sync.Mutex
	Clients  map[net.Conn]*Client
	Messages []string
}

func NewHub() *Hub {
	return &Hub{
		Clients:  make(map[net.Conn]*Client),
		Messages: make([]string, 0),
	}
}

func (h *Hub) ClientCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.Clients)
}

func (h *Hub) AddClient(c *Client) {
	h.mu.Lock()
	// 1. Send previous message history (including past joins/leaves) to the new client
	for _, msg := range h.Messages {
		fmt.Fprintln(c.Conn, msg)
	}
	// 2. Register the new client
	h.Clients[c.Conn] = c
	h.mu.Unlock()

	// 3. Notify all other clients AND save to history (true)
	h.Broadcast(c.Conn, fmt.Sprintf("%s has joined our chat...", c.Name), true)
}

func (h *Hub) RemoveClient(c *Client) {
	h.mu.Lock()
	_, exists := h.Clients[c.Conn]
	if exists {
		delete(h.Clients, c.Conn)
	}
	h.mu.Unlock()

	if exists {
		// Notify all remaining clients AND save to history (true)
		h.Broadcast(c.Conn, fmt.Sprintf("%s has left our chat...", c.Name), true)
	}
}

// Broadcast sends a message to all clients (including sender for chat messages) and optionally saves to history
func (h *Hub) Broadcast(sender net.Conn, message string, saveHistory bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if saveHistory {
		h.Messages = append(h.Messages, message)
	}

	for conn, client := range h.Clients {
		if conn == sender {
			continue // Don't echo the message back to the person who just typed it
		}
		now := time.Now().Format("2006-01-02 15:04:05")
		fmt.Fprintf(conn, "\n%s\n[%s][%s]:", message, now, client.Name)
	}
}

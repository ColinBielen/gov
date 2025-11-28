package webservice

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Event is the message shape sent to WS clients.
type Event struct {
	JobID   string      `json:"job_id"`
	Type    string      `json:"type"`    // "status", "progress", "error", "info"
	Payload interface{} `json:"payload"` // e.g., percent, message
}

type Hub struct {
	// map jobID -> set of connections
	clients map[string]map[*websocket.Conn]struct{}
	mu      sync.RWMutex
}

var DefaultHub = NewHub()

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*websocket.Conn]struct{}),
	}
}

func (h *Hub) Subscribe(jobID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[jobID]; !ok {
		h.clients[jobID] = make(map[*websocket.Conn]struct{})
	}
	h.clients[jobID][conn] = struct{}{}
}

func (h *Hub) Unsubscribe(jobID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[jobID]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(h.clients, jobID)
		}
	}
}

func (h *Hub) Broadcast(jobID string, ev Event) {
	h.mu.RLock()
	conns := h.clients[jobID]
	h.mu.RUnlock()

	if len(conns) == 0 {
		return
	}

	data, err := json.Marshal(ev)
	if err != nil {
		log.Printf("[ws] marshal error: %v", err)
		return
	}

	// send without holding locks
	for c := range conns {
		if err := c.WriteMessage(websocket.TextMessage, data); err != nil {
			// remove on error
			log.Printf("[ws] write error for job %s: %v", jobID, err)
			h.Unsubscribe(jobID, c)
			c.Close()
		}
	}
}

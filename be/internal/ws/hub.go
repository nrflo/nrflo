// Package ws provides WebSocket functionality for real-time updates
package ws

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"be/internal/clock"
	"be/internal/logger"
)

// Hub manages WebSocket clients and broadcasts
type Hub struct {
	// Clock for timestamp generation
	clock clock.Clock

	// Registered clients
	clients map[*Client]bool

	// Client subscriptions: projectID -> ticketID -> clients
	// Empty ticketID means subscribed to all tickets in project
	subscriptions map[string]map[string]map[*Client]bool

	// Session-keyed subscriptions: sessionID -> clients. Used by console-chat
	// deltas/turn/approval events, which are ephemeral and
	// unrelated to the project:ticket subscription scope above.
	sessionSubs map[string]map[*Client]bool

	// Broadcast channel for events (subscription-scoped)
	broadcast chan *Event

	// Global broadcast channel (sent to ALL connected clients)
	globalBroadcast chan *Event

	// Session-scoped broadcast channel (sent only to a session's subscribers)
	sessionBroadcast chan *Event

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex for client operations
	mu sync.RWMutex

	// Shutdown channel
	shutdown chan struct{}

	// listeners receive a copy of each broadcast event (non-blocking fan-out)
	listeners []Listener
}

// Listener receives a copy of every broadcast event for out-of-band processing.
// OnEvent is called from a dedicated goroutine per broadcast — never on the
// broadcast loop itself — so a slow implementation cannot stall the WS pipeline.
type Listener interface {
	OnEvent(*Event)
}

// NewHub creates a new Hub instance
func NewHub(clk clock.Clock) *Hub {
	return &Hub{
		clock:            clk,
		clients:          make(map[*Client]bool),
		subscriptions:    make(map[string]map[string]map[*Client]bool),
		sessionSubs:      make(map[string]map[*Client]bool),
		broadcast:        make(chan *Event, 256),
		globalBroadcast:  make(chan *Event, 256),
		sessionBroadcast: make(chan *Event, 256),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		shutdown:         make(chan struct{}),
	}
}

// RegisterListener adds a Listener that receives a copy of every broadcast event.
// Must be called before Hub.Run(). Not thread-safe after Run starts.
func (h *Hub) RegisterListener(l Listener) {
	h.listeners = append(h.listeners, l)
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				h.removeClientSubscriptions(client)
				client.closeSend()
			}
			h.mu.Unlock()

		case event := <-h.broadcast:
			h.broadcastEvent(event)

		case event := <-h.globalBroadcast:
			h.broadcastGlobalEvent(event)

		case event := <-h.sessionBroadcast:
			h.broadcastSessionEvent(event)

		case <-h.shutdown:
			h.mu.Lock()
			for client := range h.clients {
				client.closeSend()
				delete(h.clients, client)
			}
			h.mu.Unlock()
			return
		}
	}
}

// Stop gracefully shuts down the hub
func (h *Hub) Stop() {
	close(h.shutdown)
}

// Register registers a new client
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister unregisters a client
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// Broadcast sends an event to all subscribed clients
func (h *Hub) Broadcast(event *Event) {
	select {
	case h.broadcast <- event:
	default:
		logger.Warn(context.Background(), "ws broadcast dropped: channel full", "type", event.Type)
	}
}

// BroadcastGlobal sends an event to ALL connected clients regardless of subscription.
// These are ephemeral signal events.
func (h *Hub) BroadcastGlobal(event *Event) {
	select {
	case h.globalBroadcast <- event:
	default:
		logger.Warn(context.Background(), "ws global broadcast dropped: channel full", "type", event.Type)
	}
}

// broadcastGlobalEvent stamps timestamp and sends to all connected clients.
func (h *Hub) broadcastGlobalEvent(event *Event) {
	event.Timestamp = h.clock.Now().UTC().Format(time.RFC3339Nano)

	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		h.sendToClient(client, data)
	}
}

// Subscribe adds a client subscription
func (h *Hub) Subscribe(client *Client, projectID, ticketID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Normalize to lowercase for case-insensitive matching
	projectID = strings.ToLower(projectID)
	ticketID = strings.ToLower(ticketID)

	if _, ok := h.subscriptions[projectID]; !ok {
		h.subscriptions[projectID] = make(map[string]map[*Client]bool)
	}
	if _, ok := h.subscriptions[projectID][ticketID]; !ok {
		h.subscriptions[projectID][ticketID] = make(map[*Client]bool)
	}
	h.subscriptions[projectID][ticketID][client] = true

	// Track subscription in client
	client.mu.Lock()
	client.subscriptions[subscriptionKey(projectID, ticketID)] = true
	client.mu.Unlock()
}

// Unsubscribe removes a client subscription
func (h *Hub) Unsubscribe(client *Client, projectID, ticketID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Normalize to lowercase for case-insensitive matching
	projectID = strings.ToLower(projectID)
	ticketID = strings.ToLower(ticketID)

	if projects, ok := h.subscriptions[projectID]; ok {
		if tickets, ok := projects[ticketID]; ok {
			delete(tickets, client)
			if len(tickets) == 0 {
				delete(projects, ticketID)
			}
		}
		if len(projects) == 0 {
			delete(h.subscriptions, projectID)
		}
	}

	// Remove from client tracking
	client.mu.Lock()
	delete(client.subscriptions, subscriptionKey(projectID, ticketID))
	client.mu.Unlock()
}

// removeClientSubscriptions removes all subscriptions for a client (must hold h.mu)
func (h *Hub) removeClientSubscriptions(client *Client) {
	client.mu.Lock()
	subs := make(map[string]bool)
	for k, v := range client.subscriptions {
		subs[k] = v
	}
	client.mu.Unlock()

	for key := range subs {
		projectID, ticketID := parseSubscriptionKey(key)
		if projects, ok := h.subscriptions[projectID]; ok {
			if tickets, ok := projects[ticketID]; ok {
				delete(tickets, client)
				if len(tickets) == 0 {
					delete(projects, ticketID)
				}
			}
			if len(projects) == 0 {
				delete(h.subscriptions, projectID)
			}
		}
	}

	h.removeClientSessionSubscriptions(client)
}

// broadcastEvent stamps the event timestamp, then sends to subscribed clients.
func (h *Hub) broadcastEvent(event *Event) {
	// Stamp timestamp at broadcast time
	event.Timestamp = h.clock.Now().UTC().Format(time.RFC3339Nano)

	// Fan out to registered listeners in a separate goroutine so a slow
	// listener cannot stall the WS broadcast pipeline.
	if len(h.listeners) > 0 {
		listeners := make([]Listener, len(h.listeners))
		copy(listeners, h.listeners)
		go func() {
			for _, l := range listeners {
				l.OnEvent(event)
			}
		}()
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Normalize to lowercase for case-insensitive matching
	projectID := strings.ToLower(event.ProjectID)
	ticketID := strings.ToLower(event.TicketID)

	// Marshal event once
	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	// Find all clients subscribed to this project+ticket
	sent := make(map[*Client]bool)

	// Check project-wide subscriptions (ticketID = "")
	if projects, ok := h.subscriptions[projectID]; ok {
		if clients, ok := projects[""]; ok {
			for client := range clients {
				if !sent[client] {
					h.sendToClient(client, data)
					sent[client] = true
				}
			}
		}
		// Check specific ticket subscriptions
		if clients, ok := projects[ticketID]; ok {
			for client := range clients {
				if !sent[client] {
					h.sendToClient(client, data)
					sent[client] = true
				}
			}
		}
	}

}

// sendToClient sends data to a project/ticket subscriber. A full buffer means
// the client cannot keep up: close it so it reconnects and re-fetches state.
func (h *Hub) sendToClient(client *Client, data []byte) {
	if !client.trySend(data) {
		client.closeSend()
	}
}

// ClientCount returns the number of connected clients
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func subscriptionKey(projectID, ticketID string) string {
	return projectID + ":" + ticketID
}

func parseSubscriptionKey(key string) (projectID, ticketID string) {
	for i := 0; i < len(key); i++ {
		if key[i] == ':' {
			return key[:i], key[i+1:]
		}
	}
	return key, ""
}

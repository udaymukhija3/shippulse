package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/shipment-tracker/service/internal/models"
	"github.com/shipment-tracker/service/internal/repository"
)

// Hub maintains the set of active clients and broadcasts messages to them
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from clients
	broadcast chan []byte

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Redis cache for pub/sub
	cache *repository.RedisCache

	// Mutex for thread-safe operations
	mu sync.RWMutex
}

// NewHub creates a new WebSocket hub
func NewHub(cache *repository.RedisCache) *Hub {
	return &Hub{
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
		cache:      cache,
	}
}

// Run starts the hub
func (h *Hub) Run(ctx context.Context) {
	// Subscribe to Redis pub/sub
	pubsub := h.cache.SubscribeToShipmentUpdates(ctx)
	defer pubsub.Close()

	// Start goroutine to receive messages from Redis
	go func() {
		ch := pubsub.Channel()
		for msg := range ch {
			h.broadcast <- []byte(msg.Payload)
		}
	}()

	// Main hub loop
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			fmt.Printf("Client registered. Total clients: %d\n", len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			fmt.Printf("Client unregistered. Total clients: %d\n", len(h.clients))

		case message := <-h.broadcast:
			h.broadcastToClients(message)

		case <-ctx.Done():
			h.mu.Lock()
			for client := range h.clients {
				close(client.send)
			}
			h.mu.Unlock()
			return
		}
	}
}

// broadcastToClients sends a message to all connected clients
func (h *Hub) broadcastToClients(message []byte) {
	// Parse the shipment update
	var shipment models.Shipment
	if err := json.Unmarshal(message, &shipment); err != nil {
		fmt.Printf("Error unmarshaling shipment: %v\n", err)
		return
	}

	// Create WebSocket message
	wsMessage := Message{
		Type: "shipment_update",
		Data: shipment,
	}

	messageBytes, err := json.Marshal(wsMessage)
	if err != nil {
		fmt.Printf("Error marshaling WebSocket message: %v\n", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		select {
		case client.send <- messageBytes:
		default:
			// Client's send channel is full, close it
			close(client.send)
			delete(h.clients, client)
		}
	}
}

// Message represents a WebSocket message
type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

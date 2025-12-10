package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	upgrader websocket.Upgrader
	clients  map[*websocket.Conn]bool
}

func NewWebSocketHandler() *WebSocketHandler {
	return &WebSocketHandler{
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
		clients: make(map[*websocket.Conn]bool),
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// Register client
	h.clients[conn] = true
	log.Printf("New WebSocket client connected: %s", conn.RemoteAddr())

	// Start heartbeat
	go h.heartbeat(conn)

	// Handle messages
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			delete(h.clients, conn)
			break
		}

		// Handle message
		h.handleMessage(conn, messageType, message)
	}
}

func (h *WebSocketHandler) handleMessage(conn *websocket.Conn, messageType int, message []byte) {
	// Handle different message types
	switch messageType {
	case websocket.TextMessage:
		h.handleTextMessage(conn, message)
	case websocket.BinaryMessage:
		log.Printf("Received binary message of length: %d", len(message))
	case websocket.PingMessage:
		conn.WriteMessage(websocket.PongMessage, []byte("pong"))
	case websocket.CloseMessage:
		delete(h.clients, conn)
		conn.Close()
	}
}

func (h *WebSocketHandler) handleTextMessage(conn *websocket.Conn, message []byte) {
	// Parse JSON message
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("Failed to parse WebSocket message: %v", err)
		return
	}

	// Handle message type
	msgType, ok := msg["type"].(string)
	if !ok {
		log.Printf("Message type not specified")
		return
	}

	switch msgType {
	case "ping":
		h.sendMessage(conn, map[string]interface{}{
			"type":      "pong",
			"timestamp": time.Now().Unix(),
		})
	case "subscribe":
		topic, _ := msg["topic"].(string)
		h.sendMessage(conn, map[string]interface{}{
			"type":      "subscribed",
			"topic":     topic,
			"timestamp": time.Now().Unix(),
		})
	case "unsubscribe":
		topic, _ := msg["topic"].(string)
		h.sendMessage(conn, map[string]interface{}{
			"type":      "unsubscribed",
			"topic":     topic,
			"timestamp": time.Now().Unix(),
		})
	default:
		log.Printf("Unknown message type: %s", msgType)
	}
}

func (h *WebSocketHandler) heartbeat(conn *websocket.Conn) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := conn.WriteMessage(websocket.PingMessage, []byte("heartbeat")); err != nil {
			log.Printf("Heartbeat failed: %v", err)
			delete(h.clients, conn)
			break
		}
	}
}

func (h *WebSocketHandler) sendMessage(conn *websocket.Conn, message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Printf("Failed to send message: %v", err)
	}
}

func (h *WebSocketHandler) Broadcast(message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal broadcast message: %v", err)
		return
	}

	for client := range h.clients {
		if err := client.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Failed to broadcast to client: %v", err)
			delete(h.clients, client)
			client.Close()
		}
	}
}

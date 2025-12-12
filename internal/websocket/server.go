package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/chainflow/accountmanager/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
)

// Server manages WebSocket connections
type Server struct {
	config    *config.WebSocketConfig
	jwtConfig *config.JWTConfig
	logger    *zerolog.Logger
	upgrader  websocket.Upgrader
	clients   map[uuid.UUID]*Client
	clientsMu sync.RWMutex
	broadcast chan *Message
	register  chan *Client
	unregister chan *Client
	pubsub    PubSubAdapter
}

// NewServer creates a new WebSocket server
func NewServer(
	wsConfig *config.WebSocketConfig,
	jwtConfig *config.JWTConfig,
	logger *zerolog.Logger,
	pubsub PubSubAdapter,
) *Server {
	return &Server{
		config:    wsConfig,
		jwtConfig: jwtConfig,
		logger:    logger,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// In production, validate origin against allowed list
				return true
			},
		},
		clients:    make(map[uuid.UUID]*Client),
		broadcast:  make(chan *Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		pubsub:     pubsub,
	}
}

// Start starts the WebSocket server
func (s *Server) Start(ctx context.Context) {
	s.logger.Info().Msg("Starting WebSocket server")

	// Subscribe to Redis pub/sub channels
	if s.pubsub != nil {
		go s.handlePubSub(ctx)
	}

	// Run the hub
	go s.run(ctx)
}

// HandleConnection handles a WebSocket upgrade request
func (s *Server) HandleConnection(w http.ResponseWriter, r *http.Request) {
	// Extract and validate JWT token
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Missing token", http.StatusUnauthorized)
		return
	}

	userID, err := s.validateToken(token)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to upgrade connection")
		return
	}

	// Create client
	client := NewClient(userID, conn, s)

	// Register client
	s.register <- client

	// Start client handlers
	go client.writePump()
	go client.readPump()

	s.logger.Info().
		Str("user_id", userID.String()).
		Str("remote_addr", r.RemoteAddr).
		Msg("WebSocket connection established")
}

// run manages the WebSocket hub
func (s *Server) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			s.logger.Info().Msg("Shutting down WebSocket server")
			s.shutdown()
			return

		case client := <-s.register:
			s.clientsMu.Lock()
			s.clients[client.ID] = client
			s.clientsMu.Unlock()

			s.logger.Info().
				Str("client_id", client.ID.String()).
				Str("user_id", client.UserID.String()).
				Msg("Client registered")

			// Send welcome message
			client.Send(&Message{
				Type: MessageTypeConnected,
				Data: map[string]any{
					"client_id": client.ID,
					"timestamp": time.Now().Format(time.RFC3339),
				},
			})

		case client := <-s.unregister:
			s.clientsMu.Lock()
			if _, ok := s.clients[client.ID]; ok {
				delete(s.clients, client.ID)
				close(client.send)
			}
			s.clientsMu.Unlock()

			s.logger.Info().
				Str("client_id", client.ID.String()).
				Str("user_id", client.UserID.String()).
				Msg("Client unregistered")

		case message := <-s.broadcast:
			s.broadcastMessage(message)
		}
	}
}

// handlePubSub listens to Redis pub/sub and broadcasts to clients
func (s *Server) handlePubSub(ctx context.Context) {
	ch := s.pubsub.Subscribe(ctx, "accountmanager:events")

	for {
		select {
		case <-ctx.Done():
			return

		case msg := <-ch:
			// Parse message
			var broadcastMsg Message
			if err := json.Unmarshal([]byte(msg.Payload), &broadcastMsg); err != nil {
				s.logger.Error().Err(err).Msg("Failed to parse pub/sub message")
				continue
			}

			// Broadcast to connected clients
			s.broadcast <- &broadcastMsg
		}
	}
}

// broadcastMessage sends a message to relevant clients
func (s *Server) broadcastMessage(message *Message) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()

	for _, client := range s.clients {
		// Filter by user ID if specified
		if message.UserID != nil && client.UserID != *message.UserID {
			continue
		}

		// Send message
		select {
		case client.send <- message:
		default:
			// Client send buffer is full, close connection
			close(client.send)
			delete(s.clients, client.ID)
		}
	}
}

// BroadcastToUser sends a message to a specific user
func (s *Server) BroadcastToUser(userID uuid.UUID, msgType MessageType, data map[string]any) {
	message := &Message{
		Type:   msgType,
		UserID: &userID,
		Data:   data,
	}

	// Publish to Redis for multi-instance support
	if s.pubsub != nil {
		payload, _ := json.Marshal(message)
		s.pubsub.Publish(context.Background(), "accountmanager:events", string(payload))
	} else {
		// Local broadcast only
		s.broadcast <- message
	}
}

// shutdown gracefully shuts down all connections
func (s *Server) shutdown() {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()

	for _, client := range s.clients {
		client.Close()
	}
}

// validateToken validates a JWT token and extracts the user ID
func (s *Server) validateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.jwtConfig.Secret), nil
	})

	if err != nil || !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid claims")
	}

	userIDStr, ok := claims["sub"].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("missing user ID")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID format")
	}

	return userID, nil
}

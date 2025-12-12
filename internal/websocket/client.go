package websocket

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512 * 1024 // 512 KB
)

// Client represents a WebSocket client connection
type Client struct {
	ID     uuid.UUID
	UserID uuid.UUID
	conn   *websocket.Conn
	server *Server
	send   chan *Message
}

// NewClient creates a new WebSocket client
func NewClient(userID uuid.UUID, conn *websocket.Conn, server *Server) *Client {
	return &Client{
		ID:     uuid.New(),
		UserID: userID,
		conn:   conn,
		server: server,
		send:   make(chan *Message, 256),
	}
}

// readPump reads messages from the WebSocket connection
func (c *Client) readPump() {
	defer func() {
		c.server.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.server.logger.Error().Err(err).Msg("WebSocket read error")
			}
			break
		}

		// Handle incoming message
		c.handleIncomingMessage(message)
	}
}

// writePump writes messages to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Channel closed
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Write message
			if err := c.conn.WriteJSON(message); err != nil {
				c.server.logger.Error().Err(err).Msg("Failed to write message")
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleIncomingMessage processes incoming messages from the client
func (c *Client) handleIncomingMessage(data []byte) {
	var msg IncomingMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		c.server.logger.Error().Err(err).Msg("Failed to parse incoming message")
		return
	}

	switch msg.Type {
	case "subscribe":
		c.handleSubscribe(msg.Channel)
	case "unsubscribe":
		c.handleUnsubscribe(msg.Channel)
	case "ping":
		c.Send(&Message{
			Type: MessageTypePong,
			Data: map[string]any{"timestamp": time.Now().Format(time.RFC3339)},
		})
	default:
		c.server.logger.Warn().Str("type", msg.Type).Msg("Unknown message type")
	}
}

// handleSubscribe handles subscription requests
func (c *Client) handleSubscribe(channel string) {
	c.server.logger.Info().
		Str("client_id", c.ID.String()).
		Str("channel", channel).
		Msg("Client subscribed to channel")

	c.Send(&Message{
		Type: MessageTypeSubscribed,
		Data: map[string]any{
			"channel": channel,
		},
	})
}

// handleUnsubscribe handles unsubscription requests
func (c *Client) handleUnsubscribe(channel string) {
	c.server.logger.Info().
		Str("client_id", c.ID.String()).
		Str("channel", channel).
		Msg("Client unsubscribed from channel")

	c.Send(&Message{
		Type: MessageTypeUnsubscribed,
		Data: map[string]any{
			"channel": channel,
		},
	})
}

// Send sends a message to the client
func (c *Client) Send(message *Message) {
	select {
	case c.send <- message:
	default:
		c.server.logger.Warn().
			Str("client_id", c.ID.String()).
			Msg("Client send buffer full, dropping message")
	}
}

// Close closes the client connection
func (c *Client) Close() {
	c.conn.Close()
}

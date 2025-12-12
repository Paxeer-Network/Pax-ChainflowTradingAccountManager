package websocket

import (
	"context"
)

// PubSubMessage represents a pub/sub message
type PubSubMessage struct {
	Channel string
	Payload string
}

// PubSubAdapter is an interface for pub/sub implementations
type PubSubAdapter interface {
	Publish(ctx context.Context, channel string, message string) error
	Subscribe(ctx context.Context, channels ...string) <-chan *PubSubMessage
	Close() error
}

// LocalPubSub is a simple in-memory pub/sub for development
type LocalPubSub struct {
	subscribers map[string][]chan *PubSubMessage
}

// NewLocalPubSub creates a new local pub/sub adapter
func NewLocalPubSub() *LocalPubSub {
	return &LocalPubSub{
		subscribers: make(map[string][]chan *PubSubMessage),
	}
}

// Publish publishes a message to a channel
func (p *LocalPubSub) Publish(ctx context.Context, channel string, message string) error {
	msg := &PubSubMessage{
		Channel: channel,
		Payload: message,
	}

	if subs, ok := p.subscribers[channel]; ok {
		for _, ch := range subs {
			select {
			case ch <- msg:
			default:
				// Channel full, skip
			}
		}
	}

	return nil
}

// Subscribe subscribes to channels and returns a message channel
func (p *LocalPubSub) Subscribe(ctx context.Context, channels ...string) <-chan *PubSubMessage {
	ch := make(chan *PubSubMessage, 256)

	for _, channel := range channels {
		p.subscribers[channel] = append(p.subscribers[channel], ch)
	}

	return ch
}

// Close closes the pub/sub adapter
func (p *LocalPubSub) Close() error {
	return nil
}

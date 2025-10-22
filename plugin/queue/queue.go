package queue

import "context"

// Plugin defines the message queue plugin interface
type Plugin interface {
	Connect(ctx context.Context) error
	Disconnect(ctx context.Context) error
	Publish(ctx context.Context, exchange, routingKey string, message []byte) error
	Subscribe(ctx context.Context, queue, consumer string, handler MessageHandler) error
	GetType() string
}

// MessageHandler is a function that handles incoming messages
type MessageHandler func(message []byte) error

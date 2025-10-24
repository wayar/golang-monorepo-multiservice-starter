package queue

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/config"
)

// RabbitMQPlugin implements Plugin for RabbitMQ
type RabbitMQPlugin struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  config.RabbitMQConfig
}

// NewRabbitMQ creates a new RabbitMQ plugin instance
func NewRabbitMQ(cfg config.RabbitMQConfig) *RabbitMQPlugin {
	return &RabbitMQPlugin{
		config: cfg,
	}
}

func (r *RabbitMQPlugin) Connect(ctx context.Context) error {
	conn, err := amqp.Dial(r.config.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	r.conn = conn
	r.channel = channel
	return nil
}

func (r *RabbitMQPlugin) Disconnect(ctx context.Context) error {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}

func (r *RabbitMQPlugin) Publish(ctx context.Context, exchange, routingKey string, message []byte) error {
	return r.channel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        message,
		},
	)
}

func (r *RabbitMQPlugin) Subscribe(ctx context.Context, queue, consumer string, handler MessageHandler) error {
	msgs, err := r.channel.Consume(
		queue,
		consumer,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				// Log error but continue processing
				fmt.Printf("Error handling message: %v\n", err)
			}
		}
	}()

	return nil
}

func (r *RabbitMQPlugin) GetType() string {
	return "rabbitmq"
}

// GetChannel returns the underlying amqp.Channel instance
func (r *RabbitMQPlugin) GetChannel() *amqp.Channel {
	return r.channel
}

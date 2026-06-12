package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/lingga/fnb-ordering-service/internal/commons"
	amqp "github.com/rabbitmq/amqp091-go"
)

const OrdersQueue = "orders"

type RabbitMQ struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewRabbitMQ() (*RabbitMQ, func(), error) {
	url, err := commons.GetEnv("RABBITMQ_URL")
	if err != nil {
		return nil, nil, err
	}

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, fmt.Errorf("rabbitmq dial: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("rabbitmq channel: %w", err)
	}

	_, err = ch.QueueDeclare(OrdersQueue, true, false, false, false, nil)
	if err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("rabbitmq declare queue: %w", err)
	}

	close := func() {
		_ = ch.Close()
		_ = conn.Close()
	}
	return &RabbitMQ{conn: conn, ch: ch}, close, nil
}

func (r *RabbitMQ) Publish(ctx context.Context, queueName string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	// publish message to queue
	return r.ch.PublishWithContext(ctx, "", queueName, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}

func (r *RabbitMQ) Consume(queueName string, handler func(body []byte) error) error {
	msgs, err := r.ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("rabbitmq consume: %w", err)
	}

	// process messages in a background goroutine
	//  blocks on range until the channel is closed
	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				log.Printf("consumer error: %v", err)
				_ = msg.Nack(false, true)
				continue
			}
			_ = msg.Ack(false)
		}
	}()

	return nil
}

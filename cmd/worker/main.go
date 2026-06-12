package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/lingga/fnb-ordering-service/internal/platform/queue"
)

type orderEvent struct {
	OrderID     int64  `json:"order_id"`
	TotalAmount int64  `json:"total_amount"`
	ItemCount   int    `json:"item_count"`
	PlacedAt    string `json:"placed_at"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// create rabbitmq client
	mq, closeMQ, err := queue.NewRabbitMQ()
	if err != nil {
		log.Fatalf("rabbitmq: %v", err)
	}
	defer closeMQ()

	// run consumer listening on an orderEvent
	err = mq.Consume(queue.OrdersQueue, func(body []byte) error {
		var event orderEvent
		if err := json.Unmarshal(body, &event); err != nil {
			return err
		}

		log.Printf("[order] id=%d total=%d items=%d placed_at=%s",
			event.OrderID, event.TotalAmount, event.ItemCount, event.PlacedAt,
		)
		return nil
	})
	if err != nil {
		log.Fatalf("consume: %v", err)
	}

	log.Println("worker listening for orders...")
	<-ctx.Done()
	log.Println("worker shutting down...")
}

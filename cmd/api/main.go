package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lingga/fnb-ordering-service/internal/commons"
	"github.com/lingga/fnb-ordering-service/internal/menu"
	"github.com/lingga/fnb-ordering-service/internal/order"
	platformdb "github.com/lingga/fnb-ordering-service/internal/platform/db"
	"github.com/lingga/fnb-ordering-service/internal/platform/httpx"
	"github.com/lingga/fnb-ordering-service/internal/platform/queue"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// create db client
	db, closeDB, err := platformdb.OpenFromEnv()
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer closeDB()

	// create rabbitmq client
	mq, closeMQ, err := queue.NewRabbitMQ()
	if err != nil {
		log.Fatalf("rabbitmq: %v", err)
	}
	defer closeMQ()

	// register routes under /v1
	r := httpx.NewRouter()
	r.Route("/v1", func(v1 httpx.Router) {
		menu.Init(v1, db)
		order.Init(v1, db, mq)
	})

	addr := commons.GetEnvDefault("HTTP_ADDR", ":8080")
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("api listening on %s", addr)
		// start server & blocks until the server stops.
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	// Block until a shutdown signal or a startup error
	select {
	case err := <-errCh:
		log.Fatalf("server: %v", err)
	case <-ctx.Done():
	}
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

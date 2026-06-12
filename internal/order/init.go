package order

import (
	"database/sql"

	"github.com/lingga/fnb-ordering-service/internal/platform/httpx"
	"github.com/lingga/fnb-ordering-service/internal/platform/queue"
)

func Init(r httpx.Router, db *sql.DB, mq *queue.RabbitMQ) {
	store := NewStore(db)
	svc := NewService(store, mq)
	RegisterHTTP(r, svc)
}

package menu

import (
	"database/sql"

	"github.com/lingga/fnb-ordering-service/internal/platform/httpx"
)

func Init(r httpx.Router, db *sql.DB) {
	store := NewStore(db)
	svc := NewService(store)
	RegisterHTTP(r, svc)
}

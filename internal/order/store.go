package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lingga/fnb-ordering-service/internal/commons"
)

type dbtx interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Store struct {
	db        *sql.DB
	conn      dbtx
	dbTimeout time.Duration
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db, conn: db, dbTimeout: commons.DBTimeout}
}

var _ Repo = (*Store)(nil)

func (s *Store) WithTx(ctx context.Context, fn func(Repo) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(&Store{db: s.db, conn: tx, dbTimeout: s.dbTimeout}); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetItemsByIDs(ctx context.Context, ids []int64) ([]itemDetail, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(
		`SELECT id, name, price, is_available FROM items WHERE id IN (%s)`,
		strings.Join(placeholders, ", "),
	)

	rows, err := s.conn.QueryContext(dbCtx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []itemDetail
	for rows.Next() {
		var d itemDetail
		if err := rows.Scan(&d.ID, &d.Name, &d.Price, &d.IsAvailable); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (s *Store) InsertOrder(ctx context.Context, totalAmount int64) (int64, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	var id int64
	err := s.conn.QueryRowContext(dbCtx,
		`INSERT INTO orders (total_amount) VALUES ($1) RETURNING id`, totalAmount,
	).Scan(&id)
	return id, err
}

func (s *Store) InsertOrderItem(ctx context.Context, orderID, itemID int64, quantity int, unitPrice, subtotal int64) error {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	_, err := s.conn.ExecContext(dbCtx, `
		INSERT INTO order_items (order_id, item_id, quantity, unit_price, subtotal)
		VALUES ($1, $2, $3, $4, $5)
	`, orderID, itemID, quantity, unitPrice, subtotal)
	return err
}

func (s *Store) GetOrderByID(ctx context.Context, id int64) (*order, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	var o order
	err := s.conn.QueryRowContext(dbCtx, `
		SELECT id, status, total_amount, created_at, COALESCE(updated_at::text, '')
		FROM orders WHERE id = $1
	`, id).Scan(&o.ID, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &o, err
}

func (s *Store) GetOrderItems(ctx context.Context, orderID int64) ([]orderItem, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	rows, err := s.conn.QueryContext(dbCtx, `
		SELECT oi.id, oi.order_id, oi.item_id, i.name,
		       oi.quantity, oi.unit_price, oi.subtotal, oi.created_at
		FROM order_items oi
		JOIN items i ON i.id = oi.item_id
		WHERE oi.order_id = $1
		ORDER BY oi.id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []orderItem
	for rows.Next() {
		var oi orderItem
		if err := rows.Scan(
			&oi.ID, &oi.OrderID, &oi.ItemID, &oi.ItemName,
			&oi.Quantity, &oi.UnitPrice, &oi.Subtotal, &oi.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, oi)
	}
	return items, rows.Err()
}

func (s *Store) UpdateStatus(ctx context.Context, id int64, status string) error {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	_, err := s.conn.ExecContext(dbCtx, `
		UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2
	`, status, id)
	return err
}

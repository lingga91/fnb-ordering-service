package menu

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lingga/fnb-ordering-service/internal/commons"
)

type Store struct {
	db        *sql.DB
	dbTimeout time.Duration
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db, dbTimeout: commons.DBTimeout}
}

var _ Repo = (*Store)(nil)

func (s *Store) GetActiveCategories(ctx context.Context) ([]category, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	rows, err := s.db.QueryContext(dbCtx,
		`SELECT id, name FROM categories WHERE is_active = TRUE ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []category
	for rows.Next() {
		var c category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (s *Store) GetItemsByCategory(ctx context.Context, categoryID int64) ([]item, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	rows, err := s.db.QueryContext(dbCtx, `
		SELECT id, category_id, name, COALESCE(description, ''), price, is_available
		FROM items
		WHERE category_id = $1 AND is_available = TRUE
		ORDER BY id
	`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []item
	for rows.Next() {
		var m item
		if err := rows.Scan(&m.ID, &m.CategoryID, &m.Name, &m.Description, &m.Price, &m.IsAvailable); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (s *Store) GetItemByID(ctx context.Context, id int64) (*item, error) {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	var m item
	err := s.db.QueryRowContext(dbCtx, `
		SELECT id, category_id, name, COALESCE(description, ''), price, is_available
		FROM items
		WHERE id = $1
	`, id).Scan(&m.ID, &m.CategoryID, &m.Name, &m.Description, &m.Price, &m.IsAvailable)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &m, err
}

func (s *Store) UpdateAvailability(ctx context.Context, id int64, isAvailable bool) error {
	dbCtx, cancel := context.WithTimeout(ctx, s.dbTimeout)
	defer cancel()

	_, err := s.db.ExecContext(dbCtx, `
		UPDATE items SET is_available = $1, updated_at = NOW() WHERE id = $2
	`, isAvailable, id)
	return err
}

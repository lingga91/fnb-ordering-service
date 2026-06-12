package order

import "context"

// Repo defines all data access operations for the order domain.
type Repo interface {
	// GetItemsByIDs fetches menu items by IDs from the items table.
	GetItemsByIDs(ctx context.Context, ids []int64) ([]itemDetail, error)

	// InsertOrder creates a new order record and returns the generated order ID.
	InsertOrder(ctx context.Context, totalAmount int64) (int64, error)

	// InsertOrderItem creates a single line item belonging to an order.
	InsertOrderItem(ctx context.Context, orderID, itemID int64, quantity int, unitPrice, subtotal int64) error

	// GetOrderByID fetches an order by its ID. Returns ErrNotFound if not found.
	GetOrderByID(ctx context.Context, id int64) (*order, error)

	// GetOrderItems fetches all line items for an order, joined with item names.
	GetOrderItems(ctx context.Context, orderID int64) ([]orderItem, error)

	// UpdateStatus updates the status of an order.
	UpdateStatus(ctx context.Context, id int64, status string) error

	// WithTx executes fn inside a database transaction.
	// The tx-scoped Repo passed to fn shares the same transaction.
	WithTx(ctx context.Context, fn func(Repo) error) error
}

// Publisher publishes events to a message queue.
type Publisher interface {
	Publish(ctx context.Context, queue string, payload any) error
}

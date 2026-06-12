package menu

import "context"

type Repo interface {
	// GetActiveCategories returns all active categories.
	GetActiveCategories(ctx context.Context) ([]category, error)

	// GetItemsByCategory returns all available items belonging to the given category.
	GetItemsByCategory(ctx context.Context, categoryID int64) ([]item, error)

	// GetItemByID returns a single item by ID. Returns ErrNotFound if not found.
	GetItemByID(ctx context.Context, id int64) (*item, error)

	// UpdateAvailability sets the is_available flag for the given item.
	UpdateAvailability(ctx context.Context, id int64, isAvailable bool) error
}

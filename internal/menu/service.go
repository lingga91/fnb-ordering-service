package menu

import "context"

type Service struct {
	repo Repo
}

func NewService(repo Repo) *Service {
	return &Service{repo: repo}
}

// GetMenu returns all active categories with their available items.
func (s *Service) GetMenu(ctx context.Context) (*MenuResponse, error) {
	categories, err := s.repo.GetActiveCategories(ctx)
	if err != nil {
		return nil, err
	}

	var menuCategories []MenuCategory
	for _, c := range categories {
		items, err := s.repo.GetItemsByCategory(ctx, c.ID)
		if err != nil {
			return nil, err
		}

		menuItems := make([]MenuItem, len(items))
		for i, item := range items {
			menuItems[i] = toMenuItem(item)
		}

		menuCategories = append(menuCategories, MenuCategory{
			ID:    c.ID,
			Name:  c.Name,
			Items: menuItems,
		})
	}

	if menuCategories == nil {
		menuCategories = []MenuCategory{}
	}

	return &MenuResponse{Categories: menuCategories}, nil
}

// GetItemByID returns a single menu item by its ID.
// Returns ErrNotFound if the item does not exist or is unavailable.
func (s *Service) GetItemByID(ctx context.Context, id int64) (*MenuItem, error) {
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !item.IsAvailable {
		return nil, ErrNotFound
	}
	resp := toMenuItem(*item)
	return &resp, nil
}

// UpdateAvailability toggles the availability of a menu item.
func (s *Service) UpdateAvailability(ctx context.Context, id int64, req UpdateAvailabilityRequest) error {
	if _, err := s.repo.GetItemByID(ctx, id); err != nil {
		return err
	}
	return s.repo.UpdateAvailability(ctx, id, req.IsAvailable)
}

func toMenuItem(m item) MenuItem {
	return MenuItem{
		ID:          m.ID,
		CategoryID:  m.CategoryID,
		Name:        m.Name,
		Description: m.Description,
		Price:       m.Price,
		IsAvailable: m.IsAvailable,
	}
}

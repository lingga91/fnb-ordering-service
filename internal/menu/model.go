package menu

type category struct {
	ID        int64
	Name      string
	IsActive  bool
	CreatedAt string
	UpdatedAt string
}

type item struct {
	ID          int64
	CategoryID  int64
	Name        string
	Description string
	Price       int64
	IsAvailable bool
	CreatedAt   string
	UpdatedAt   string
}

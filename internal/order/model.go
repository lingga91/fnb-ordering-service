package order

type order struct {
	ID          int64
	Status      string
	TotalAmount int64
	CreatedAt   string
	UpdatedAt   string
}

type orderItem struct {
	ID        int64
	OrderID   int64
	ItemID    int64
	ItemName  string
	Quantity  int
	UnitPrice int64
	Subtotal  int64
	CreatedAt string
}

type itemDetail struct {
	ID          int64
	Name        string
	Price       int64
	IsAvailable bool
}

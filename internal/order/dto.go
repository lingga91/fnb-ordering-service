package order

type OrderItemRequest struct {
	ItemID   int64 `json:"item_id"`
	Quantity int   `json:"quantity"`
}

type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items"`
}

func (r *CreateOrderRequest) Validate() error {
	if len(r.Items) == 0 {
		return ErrValidation("items must not be empty")
	}
	seen := make(map[int64]bool)
	for _, item := range r.Items {
		if item.ItemID <= 0 {
			return ErrValidation("item_id must be a positive integer")
		}
		if item.Quantity <= 0 {
			return ErrValidation("quantity must be greater than 0")
		}
		if seen[item.ItemID] {
			return ErrValidation("duplicate item_id in order")
		}
		seen[item.ItemID] = true
	}
	return nil
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

func (r *UpdateStatusRequest) Validate() error {
	switch r.Status {
	case "preparing", "ready", "completed":
		return nil
	default:
		return ErrValidation("status must be one of: preparing, ready, completed")
	}
}

type OrderItems struct {
	ID        int64  `json:"id"`
	ItemID    int64  `json:"item_id"`
	ItemName  string `json:"item_name"`
	Quantity  int    `json:"quantity"`
	UnitPrice int64  `json:"unit_price"`
	Subtotal  int64  `json:"subtotal"`
}

type OrderResponse struct {
	ID          int64        `json:"id"`
	Status      string       `json:"status"`
	TotalAmount int64        `json:"total_amount"`
	Items       []OrderItems `json:"items"`
	CreatedAt   string       `json:"created_at"`
	UpdatedAt   string       `json:"updated_at"`
}

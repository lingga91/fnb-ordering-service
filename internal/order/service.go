package order

import (
	"context"
	"time"

	"github.com/lingga/fnb-ordering-service/internal/platform/queue"
)

// validTransitions defines the allowed order status progression.
var validTransitions = map[string]string{
	"received":  "preparing",
	"preparing": "ready",
	"ready":     "completed",
}

type orderEvent struct {
	OrderID     int64  `json:"order_id"`
	TotalAmount int64  `json:"total_amount"`
	ItemCount   int    `json:"item_count"`
	PlacedAt    string `json:"placed_at"`
}

type Service struct {
	repo      Repo
	publisher Publisher
}

func NewService(repo Repo, publisher Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

// PlaceOrder validates items, calculates the total, persists the order in a
// transaction, and publishes an event to the queue for downstream processing.
func (s *Service) PlaceOrder(ctx context.Context, req CreateOrderRequest) (*OrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Collect item IDs to fetch in a single query.
	ids := make([]int64, len(req.Items))
	for i, item := range req.Items {
		ids[i] = item.ItemID
	}

	itemDetails, err := s.repo.GetItemsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	// If DB returns fewer rows than requested, at least one ID doesn't exist.
	if len(itemDetails) != len(req.Items) {
		return nil, ErrItemNotFound
	}

	// Build a lookup map and validate availability.
	detailMap := make(map[int64]itemDetail, len(itemDetails))
	for _, d := range itemDetails {
		if !d.IsAvailable {
			return nil, ErrItemUnavailable
		}
		detailMap[d.ID] = d
	}

	type lineItem struct {
		itemID    int64
		quantity  int
		unitPrice int64
		subtotal  int64
	}

	// Calculate per-line subtotals and the order total (all values in cents).
	lines := make([]lineItem, len(req.Items))
	var total int64
	for i, reqItem := range req.Items {
		d := detailMap[reqItem.ItemID]
		sub := d.Price * int64(reqItem.Quantity)
		total += sub
		lines[i] = lineItem{
			itemID:    reqItem.ItemID,
			quantity:  reqItem.Quantity,
			unitPrice: d.Price,
			subtotal:  sub,
		}
	}

	// Persist order and all line items atomically.
	var orderID int64
	err = s.repo.WithTx(ctx, func(tx Repo) error {
		var err error
		orderID, err = tx.InsertOrder(ctx, total)
		if err != nil {
			return err
		}
		for _, line := range lines {
			if err := tx.InsertOrderItem(ctx, orderID, line.itemID, line.quantity,
				line.unitPrice, line.subtotal,
			); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Publish event for worker consumption. Failure is non-fatal — a queue
	// issue should not roll back a successfully placed order.
	_ = s.publisher.Publish(ctx, queue.OrdersQueue, orderEvent{
		OrderID:     orderID,
		TotalAmount: total,
		ItemCount:   len(req.Items),
		PlacedAt:    time.Now().UTC().Format(time.RFC3339),
	})

	return s.GetByID(ctx, orderID)
}

// GetByID fetches an order with all its line items.
func (s *Service) GetByID(ctx context.Context, id int64) (*OrderResponse, error) {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	items, err := s.repo.GetOrderItems(ctx, id)
	if err != nil {
		return nil, err
	}

	return toOrderResponse(o, items), nil
}

// UpdateStatus advances the order to the next status.
// Only valid transitions are allowed: received → preparing → ready → completed.
func (s *Service) UpdateStatus(ctx context.Context, id int64, req UpdateStatusRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	if validTransitions[o.Status] != req.Status {
		return ErrInvalidStatus
	}

	return s.repo.UpdateStatus(ctx, id, req.Status)
}

func toOrderResponse(o *order, items []orderItem) *OrderResponse {
	orderItems := make([]OrderItems, len(items))
	for i, oi := range items {
		orderItems[i] = OrderItems{
			ID:        oi.ID,
			ItemID:    oi.ItemID,
			ItemName:  oi.ItemName,
			Quantity:  oi.Quantity,
			UnitPrice: oi.UnitPrice,
			Subtotal:  oi.Subtotal,
		}
	}
	return &OrderResponse{
		ID:          o.ID,
		Status:      o.Status,
		TotalAmount: o.TotalAmount,
		Items:       orderItems,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
	}
}

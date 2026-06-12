# F&B Ordering Service

A production-intentioned REST API for menu management and order placement for a single merchant, built in Go.

## Tech Stack

- **Go** — HTTP server with chi router
- **PostgreSQL** — primary data store (raw SQL, no ORM)
- **RabbitMQ** — async event queue for order processing
- **Docker Compose** — local development environment
- **Goose** — database migrations and seeding

---

## Getting Started

**Prerequisites:**
- [Docker](https://docs.docker.com/get-docker/) v24+
- [Docker Compose](https://docs.docker.com/compose/install/) v2+

```bash
# 1. Clone the repository
git clone <repo-url>
cd fnb-ordering-service

# 2. Copy environment file
cp .env.sample .env

# 3. Start all services
docker compose up
```

On first start, the container will automatically:
- Run all database migrations
- Seed the database with sample categories and menu items

The API will be available at `http://localhost:8082`.

---

## API Endpoints

### Menu

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/v1/menu` | Return active menu grouped by category |
| GET | `/v1/menu/items/:id` | Return a single menu item |
| PATCH | `/v1/menu/items/:id` | Update item availability |

### Orders

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/orders` | Place a new order |
| GET | `/v1/orders/:id` | Return order details and status |
| PATCH | `/v1/orders/:id/status` | Advance order status |

### Order Status Flow

```
received → preparing → ready → completed
```

---

## Example Requests

**Place an order**
```bash
curl -X POST http://localhost:8082/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      { "item_id": 1, "quantity": 2 },
      { "item_id": 4, "quantity": 1 }
    ]
  }'
```

**Update order status**
```bash
curl -X PATCH http://localhost:8082/v1/orders/1/status \
  -H "Content-Type: application/json" \
  -d '{ "status": "preparing" }'
```

**Update item availability**
```bash
curl -X PATCH http://localhost:8082/v1/menu/items/1 \
  -H "Content-Type: application/json" \
  -d '{ "is_available": false }'
```

---

## Monetary Values

All monetary fields (`price`, `unit_price`, `subtotal`, `total_amount`) are returned as **integers in cents**. Clients are responsible for converting to the display currency (e.g. `2750` → `RM 27.50`).

---

## Async Processing

When an order is placed, an event is published to the `orders` RabbitMQ queue. The worker service consumes the event and logs a structured summary:

```
[order] id=1 total=2750 items=2 placed_at=2026-06-11T10:00:00Z
```

This simulates a kitchen display trigger or notification dispatch.

---

## Design Questions

### 1. API Contract Decision

`POST /orders` returns `201 Created` with the full order object — including all line items, calculated subtotals, and initial status — rather than just the order ID. This is non-obvious because it adds a small cost on the write path (a second DB read after insert), but it saves the client a mandatory follow-up `GET /orders/:id` call that would otherwise always happen. For an ordering flow where the client needs to display a confirmation screen immediately, the round trip saved is worth more than the extra query.

A second decision was treating the `GET /menu` and `GET /menu/items/:id` endpoints as public-facing rather than admin-facing. The spec describes "menu management" which is ambiguous, but since there is no authentication layer and `PATCH /menu/items/:id` is the only write operation, the `GET` endpoints are more naturally customer-facing — returning only active categories and available items. Unavailable items are still validated and rejected at order placement regardless.

### 2. Versioning

The API already uses URL path versioning — all routes are mounted under `/v1`. To introduce a breaking change, the new shape would be added under `/v2` (e.g. `GET /v2/menu`) while `/v1` stays unchanged. Both versions run in the same binary. `/v1` can be removed after a deprecation window communicated via a `Sunset` response header.

### 3. What I'd Do Differently With More Time

I would fix the N+1 query problem in `GET /menu` — currently it fires one query per category, so a 5-category menu costs 6 queries. The fix is to split it into `GET /menu/categories` and `GET /menu/items?category_id=X`. On first load the client calls both in parallel — reducing the server to 2 simple queries instead of N+1. When the user filters by category, only the items endpoint is re-called. I would also add `limit`/`offset` pagination to both endpoints, since the current implementation fetches everything in a single unbounded query which won't scale as the menu grows.

### 4. Production Gap

The most significant missing piece is a cart. Currently `POST /orders` accepts items directly, meaning the client must know exactly what to order in a single request with no review step. In a real F&B app, a customer adds items to a cart, reviews the total, and only then confirms. Without a cart, there is no way to incrementally build an order, adjust quantities, or apply promotions before checkout — making the API unsuitable as a direct backend for a customer-facing app.

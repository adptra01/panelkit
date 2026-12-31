// Package docsnippets holds compilation-checked copies of the Go examples
// published in site/index.html. The models are deliberately neutral (blog and
// shop vocabulary only) so every snippet builds and vets with the panelkit
// module itself.
package docsnippets

import "time"

// Article is the publishing model used by the resource builder and action
// examples.
type Article struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Status     string    `json:"status"`
	AuthorID   int64     `json:"author_id"`
	CategoryID *int64    `json:"category_id"`
	ViewCount  int64     `json:"view_count"`
	Draft      bool      `json:"draft"`
	Published  bool      `json:"published"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Author backs the belongs-to relation declared on Article.
type Author struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Product is used by the CSV import and streaming export examples.
type Product struct {
	ID         int64     `json:"id"`
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	PriceCents int64     `json:"price_cents"`
	Active     bool      `json:"active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Order completes the neutral shop vocabulary used by the query examples.
type Order struct {
	ID         int64     `json:"id"`
	OrderNo    string    `json:"order_no"`
	Status     string    `json:"status"`
	TotalCents int64     `json:"total_cents"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Post backs the resource-builder, schema, action and testkit snippets.
type Post struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Status     string    `json:"status"`
	AuthorID   int64     `json:"author_id"`
	CategoryID *int64    `json:"category_id"`
	ViewCount  int64     `json:"view_count"`
	Published  bool      `json:"published"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// AuditLog backs the view-only allowlist snippet.
type AuditLog struct {
	ID        int64     `json:"id"`
	Action    string    `json:"action"`
	Entity    string    `json:"entity"`
	CreatedAt time.Time `json:"created_at"`
}

// OrderItem backs the belongs-to relation snippet.
type OrderItem struct {
	ID        int64 `json:"id"`
	OrderID   int64 `json:"order_id"`
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

// Invoice backs the policy snippet.
type Invoice struct {
	ID          int64     `json:"id"`
	OrderID     int64     `json:"order_id"`
	AmountCents int64     `json:"amount_cents"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

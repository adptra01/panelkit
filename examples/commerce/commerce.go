// Package commerce is a neutral reference consumer of panelkit: product
// catalog, orders, order lines and invoices for an online store.
package commerce

import (
	"time"

	"github.com/adptra01/panelkit"
)

type Product struct {
	ID           int64     `json:"id"`
	SKU          string    `json:"sku"`
	Name         string    `json:"name"`
	PriceCents   int64     `json:"price_cents"`
	StockOnHand  int64     `json:"stock_on_hand"`
	Version      int64     `json:"version"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Order struct {
	ID              int64     `json:"id"`
	OrderNo         string    `json:"order_no"`
	CustomerEmail   string    `json:"customer_email"`
	Status          string    `json:"status"`
	TotalCents      int64     `json:"total_cents"`
	Version         int64     `json:"version"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type OrderItem struct {
	ID           int64 `json:"id"`
	OrderID      int64 `json:"order_id"`
	ProductID    int64 `json:"product_id"`
	Quantity     int64 `json:"quantity"`
	UnitPriceCents int64 `json:"unit_price_cents"`
}

type Invoice struct {
	ID           int64     `json:"id"`
	OrderID      int64     `json:"order_id"`
	InvoiceNo    string    `json:"invoice_no"`
	AmountCents  int64     `json:"amount_cents"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Resources declares the commerce admin surface.
func Resources() []*panelkit.Resource {
	return []*panelkit.Resource{
		panelkit.NewResource[Product]("products", "products").
			AllowCreate("sku", "name", "price_cents", "stock_on_hand", "active").
			AllowUpdate("name", "price_cents", "stock_on_hand", "active").
			Searchable("sku", "name").
			Build(),
		panelkit.NewResource[Order]("orders", "orders").
			AllowCreate("order_no", "customer_email", "status", "total_cents").
			AllowUpdate("status", "total_cents").
			Searchable("order_no", "customer_email", "status").
			Build(),
		panelkit.NewResource[OrderItem]("order_items", "order_items").
			BelongsTo("order", "orders").
			BelongsTo("product", "products").
			AllowCreate("order_id", "product_id", "quantity", "unit_price_cents").
			AllowUpdate("quantity", "unit_price_cents").
			Build(),
		panelkit.NewResource[Invoice]("invoices", "invoices").
			BelongsTo("order", "orders").
			AllowCreate("order_id", "invoice_no", "amount_cents", "status").
			AllowUpdate("status").
			Searchable("invoice_no", "status").
			Build(),
	}
}

// Package returns the panelkit package mounted by the example host.
func Package() *panelkit.Package {
	return panelkit.New(Resources()...)
}

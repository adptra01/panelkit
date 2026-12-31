package docsnippets

import (
	"context"
	"errors"
	"strconv"

	"github.com/adptra01/panelkit"
	"go.laravel.com/auth"
)

// Snippet: #mulai (admin/resources.go)

// ArticlePolicy rejects deleting articles; every other action is allowed.
func ArticlePolicy(ctx context.Context, action string, res *panelkit.Resource) error {
	if action == "delete" {
		return errors.New("hapus artikel hanya untuk admin")
	}
	return nil
}

// QuickstartResources mirrors the quick-start resource declaration from
// site/index.html#mulai. The Article model lives in models.go.
func QuickstartResources() []*panelkit.Resource {
	return []*panelkit.Resource{
		panelkit.NewResource[Article]("articles", "articles").
			AllowCreate("title", "body", "author_id", "draft").
			AllowUpdate("title", "body", "draft").
			Searchable("title", "body").
			BelongsTo("author", "authors").
			WithPolicy(ArticlePolicy).
			Build(),
	}
}

// QuickstartPackage mirrors the quick-start package helper.
func QuickstartPackage() *panelkit.Package {
	return panelkit.New(QuickstartResources()...) // prefix default: /panelkit
}

// Snippet: #resource-builder

// PostPolicy is the host-owned policy for the builder example.
func PostPolicy(ctx context.Context, action string, res *panelkit.Resource) error {
	if action == "delete" {
		return errors.New("hapus post hanya untuk admin")
	}
	return nil
}

// BuilderPostResource mirrors the full builder chain from
// site/index.html#resource-builder, with Field("author_id", "int") added.
// The published site snippet omits author_id/author while declaring
// BelongsTo("author", "authors"); because explicit Field calls suppress JSON
// tag derivation, Validate rejects that declaration. See docsnippets_test.go.
func BuilderPostResource() *panelkit.Resource {
	return panelkit.NewResource[Post]("posts", "posts").
		Field("title", "string").
		Field("body", "string").
		Field("status", "string").
		Field("published", "bool").
		Field("author_id", "int").
		Field("category_id", "int").
		Nullable("category_id").
		ReadOnly("body").
		BelongsTo("author", "authors").
		BelongsTo("category", "categories").
		AllowCreate("title", "body", "status", "category_id", "published").
		AllowUpdate("title", "status", "published").
		Searchable("title", "body").
		PrimaryKey("id").
		WithPolicy(PostPolicy).
		Build()
}

// Snippet: #field

// DerivedProductResource leaves Field() calls out so panelkit derives every
// field from the json tags on Product (see models.go).
func DerivedProductResource() *panelkit.Resource {
	return panelkit.NewResource[Product]("products", "products").
		AllowCreate("sku", "name", "price_cents", "active").
		AllowUpdate("name", "price_cents", "active").
		Searchable("sku", "name").
		Build()
}

// Snippet: #allowlist

// AuditLogResource is the view-only audit resource example.
func AuditLogResource() *panelkit.Resource {
	return panelkit.NewResource[AuditLog]("audit-logs", "audit_logs").
		Searchable("action", "entity").
		ViewOnly(). // read-only total: Create/Update/Destroy -> 405
		Build()
}

// ArticleAllowlistResource demonstrates separate create/update allowlists.
func ArticleAllowlistResource() *panelkit.Resource {
	return panelkit.NewResource[Article]("articles", "articles").
		AllowCreate("title", "body", "author_id"). // author_id only at create
		AllowUpdate("title", "body").              // author_id cannot be updated
		Build()
}

// Snippet: #relasi

// OrderItemResource declares belongs-to relations backed by order_id and
// product_id.
func OrderItemResource() *panelkit.Resource {
	return panelkit.NewResource[OrderItem]("order-items", "order_items").
		BelongsTo("order", "orders"). // looks for order or order_id
		BelongsTo("product", "products").
		AllowCreate("order_id", "product_id", "quantity").
		AllowUpdate("quantity").
		Build()
}

// Snippet: #policy

// AdminUser is the neutral host user used by the policy example.
type AdminUser struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Role          string  `json:"role"`
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
}

// AuthIdentifier implements auth.Authenticatable.
func (u AdminUser) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

// AuthPassword implements auth.Authenticatable.
func (u AdminUser) AuthPassword() string { return u.Password }

// AuthRememberToken implements auth.Authenticatable.
func (u AdminUser) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func hasRole(user *AdminUser, roles ...string) bool {
	for _, role := range roles {
		if user.Role == role {
			return true
		}
	}
	return false
}

// InvoicePolicy mirrors the role-based policy example. The published snippet
// uses "user, ok := auth.User(ctx)", but go.laravel.com v0.7.0 exposes the
// generic auth.User[U](ctx) *U and returns nil for guests, so the snippet is
// adapted to the real API here.
func InvoicePolicy(ctx context.Context, action string, res *panelkit.Resource) error {
	user := auth.User[AdminUser](ctx)
	if user == nil {
		return errors.New("belum login")
	}
	switch action {
	case "viewAny", "view":
		return nil
	case "create", "update":
		if !hasRole(user, "CASHIER", "ADMIN") {
			return errors.New("forbidden")
		}
		return nil
	case "delete":
		if !hasRole(user, "ADMIN") {
			return errors.New("forbidden")
		}
		return nil
	}
	return errors.New("aksi tidak dikenal")
}

// InvoiceResource attaches the policy to the Invoice resource.
func InvoiceResource() *panelkit.Resource {
	return panelkit.NewResource[Invoice]("invoices", "invoices").
		AllowCreate("order_id", "amount_cents", "status").
		AllowUpdate("status").
		WithPolicy(InvoicePolicy).
		Build()
}

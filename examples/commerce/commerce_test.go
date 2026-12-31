package commerce_test

import (
	"testing"

	"github.com/adptra01/panelkit"
	"github.com/adptra01/panelkit/examples/commerce"
	"github.com/adptra01/panelkit/panelkittest"
)

func TestCommerceResourcesValidate(t *testing.T) {
	pkg := commerce.Package()
	panelkittest.ValidPackage(t, pkg)
	if len(pkg.Resources) != 4 {
		t.Fatalf("expected 4 resources, got %d", len(pkg.Resources))
	}
}

func TestCommerceRejectsBadOrderRelation(t *testing.T) {
	// A host typo must fail fast and name valid alternatives, regardless of
	// the business domain the package is embedded in.
	bad := panelkit.NewResource[commerce.OrderItem]("broken_order_items", "order_items").
		BelongsTo("ordr", "orders").
		Build()
	panelkittest.ErrorContains(t, bad.Validate(), "unknown relation", "valid relations", "order")
}

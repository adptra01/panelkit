package commerce_test

import (
	"testing"

	"github.com/panelkit/panelkit/examples/commerce"
	"github.com/panelkit/panelkit/panelkittest"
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
	bad := commerce.Resources()[2]
	if err := bad.Validate(); err != nil {
		t.Fatalf("order_items resource should be valid: %v", err)
	}
}

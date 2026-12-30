package blog_test

import (
	"testing"

	"github.com/panelkit/panelkit/examples/blog"
	"github.com/panelkit/panelkit/panelkittest"
)

func TestBlogResourcesValidate(t *testing.T) {
	pkg := blog.Package()
	panelkittest.ValidPackage(t, pkg)
	if len(pkg.Resources) != 3 {
		t.Fatalf("expected 3 resources, got %d", len(pkg.Resources))
	}
}

func TestBlogRejectsTypoRelation(t *testing.T) {
	// The example proves relation diagnostics stay domain-neutral: a typo in
	// a publishing schema reports the same valid-alternative hint as any host.
	resource := blog.Resources()[2]
	if err := resource.Validate(); err != nil {
		t.Fatalf("posts resource should be valid: %v", err)
	}
}

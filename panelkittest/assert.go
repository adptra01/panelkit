// Package panelkittest provides small assertion helpers for applications
// that declare panelkit resources in their own tests.
package panelkittest

import (
	"strings"
	"testing"

	"github.com/adptra01/panelkit"
)

// ValidPackage fails the test when package validation reports an error.
func ValidPackage(t *testing.T, pkg *panelkit.Package) {
	t.Helper()
	if err := pkg.Validate(); err != nil {
		t.Fatalf("panelkit package should be valid: %v", err)
	}
}

// ErrorContains fails unless err is non-nil and its message contains every
// wanted fragment.
func ErrorContains(t *testing.T, err error, wanted ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %v, got nil", wanted)
	}
	message := err.Error()
	for _, fragment := range wanted {
		if !strings.Contains(message, fragment) {
			t.Fatalf("error %q does not contain %q", message, fragment)
		}
	}
}

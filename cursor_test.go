package panelkit

import "testing"

func TestCursorEncodeDecodeRoundTrip(t *testing.T) {
	raw := EncodeCursor(42)
	id, err := DecodeCursor(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if id != 42 {
		t.Fatalf("id = %d, want 42", id)
	}
}

func TestCursorDecodeRejectsInvalid(t *testing.T) {
	cases := []string{"", "not-base64!!!", EncodeCursor(0), "v2:10"}
	// v2:10 encoded manually
	cases = append(cases, "djI6MTA") // base64url("v2:10")
	for _, input := range cases {
		if _, err := DecodeCursor(input); err == nil {
			t.Fatalf("expected error for %q", input)
		}
	}
}

func TestNormalizePerPage(t *testing.T) {
	if got := normalizePerPage(0); got != 50 {
		t.Fatalf("0 => %d", got)
	}
	if got := normalizePerPage(-5); got != 50 {
		t.Fatalf("-5 => %d", got)
	}
	if got := normalizePerPage(25); got != 25 {
		t.Fatalf("25 => %d", got)
	}
	if got := normalizePerPage(9999); got != 500 {
		t.Fatalf("9999 => %d", got)
	}
}

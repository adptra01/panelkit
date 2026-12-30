package panelkit

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const defaultPerPage = 50

// CursorPage is a keyset-paginated response. It is returned only when the
// caller explicitly requests cursor pagination; the default list response
// remains a plain JSON array for backward compatibility.
type CursorPage[T any] struct {
	Data       []T    `json:"data"`
	NextCursor string `json:"next_cursor,omitempty"`
	PerPage    int    `json:"per_page"`
	HasMore    bool   `json:"has_more"`
}

// EncodeCursor encodes a numeric row identifier into an opaque cursor.
func EncodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte("v1:" + strconv.FormatInt(id, 10)))
}

// DecodeCursor decodes a cursor produced by EncodeCursor.
func DecodeCursor(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("empty cursor")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid cursor encoding")
	}
	value := string(decoded)
	if !strings.HasPrefix(value, "v1:") {
		return 0, fmt.Errorf("unsupported cursor version")
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(value, "v1:"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid cursor value")
	}
	return id, nil
}

func normalizePerPage(n int) int {
	if n <= 0 {
		return defaultPerPage
	}
	if n > 500 {
		return 500
	}
	return n
}

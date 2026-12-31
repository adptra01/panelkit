package panelkit

import (
	"encoding/base64"
	"fmt"
	"reflect"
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

// stringCursorVersion prefixes cursors that carry a string primary key. It is
// deliberately not "v1": DecodeCursor must keep rejecting cursors it cannot
// turn back into a positive int64.
const stringCursorVersion = "v2:"

// EncodeCursor encodes a numeric row identifier into an opaque cursor.
func EncodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte("v1:" + strconv.FormatInt(id, 10)))
}

// DecodeCursor decodes a cursor produced by EncodeCursor. Cursors written for
// a string primary key are rejected here; use [DecodeCursorValue] to read both
// forms.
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

// EncodeStringCursor encodes a string row identifier into an opaque cursor.
// The v2 prefix keeps it distinguishable from the numeric cursors written
// before string keys were supported, so old clients stay compatible.
func EncodeStringCursor(id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(stringCursorVersion + id))
}

// DecodeCursorValue decodes any cursor panelkit emits: v1 carries an int64
// primary key and v2 a string one. Both must be non-empty after decoding.
func DecodeCursorValue(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty cursor")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor encoding")
	}
	value := string(decoded)
	switch {
	case strings.HasPrefix(value, "v1:"):
		id, err := strconv.ParseInt(strings.TrimPrefix(value, "v1:"), 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("invalid cursor value")
		}
		return id, nil
	case strings.HasPrefix(value, stringCursorVersion):
		text := strings.TrimPrefix(value, stringCursorVersion)
		if text == "" {
			return nil, fmt.Errorf("invalid cursor value")
		}
		return text, nil
	default:
		return nil, fmt.Errorf("unsupported cursor version")
	}
}

// encodeCursorValue renders a primary key value as a cursor. Values of any
// other type produce an empty cursor, which clients read as "no more pages".
func encodeCursorValue(value any) string {
	switch key := value.(type) {
	case int64:
		// Zero and negative keys are not valid positive row identifiers;
		// emitting them would create a cursor DecodeCursor rejects.
		if key <= 0 {
			return ""
		}
		return EncodeCursor(key)
	case string:
		if key == "" {
			return ""
		}
		return EncodeStringCursor(key)
	default:
		return ""
	}
}

// pkIsString reports whether the resource's primary key column holds strings,
// so cursors and keyset conditions use the matching Go type.
func (r *Resource) pkIsString() bool {
	if r.ModelType == nil || r.ModelType.Kind() != reflect.Struct {
		return false
	}
	field, ok := modelFieldByJSON(r.ModelType, r.PrimaryKey)
	if !ok {
		return false
	}
	typ := field.Type
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.Kind() == reflect.String
}

// cursorKeyValue decodes raw into the Go type of the resource's primary key.
// A cursor of the wrong shape is rejected instead of being bound to a column
// of another type, which would fail as a database error.
func (r *Resource) cursorKeyValue(raw string) (any, error) {
	value, err := DecodeCursorValue(raw)
	if err != nil {
		return nil, err
	}
	if r.pkIsString() {
		key, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("cursor does not match the primary key type")
		}
		return key, nil
	}
	key, ok := value.(int64)
	if !ok {
		return nil, fmt.Errorf("cursor does not match the primary key type")
	}
	return key, nil
}

// rowKeyValue reads the primary key out of a loaded row so the next cursor
// points past it. Unlike a hardcoded "id" lookup it follows the resource's
// declared primary key, whatever the column is called.
func (r *Resource) rowKeyValue(item any) (any, bool) {
	value := reflect.ValueOf(item)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil, false
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil, false
	}
	typ := value.Type()
	for i := 0; i < typ.NumField(); i++ {
		if jsonName(typ.Field(i)) != r.PrimaryKey {
			continue
		}
		field := value.Field(i)
		if field.Kind() == reflect.Pointer {
			if field.IsNil() {
				return nil, false
			}
			field = field.Elem()
		}
		switch field.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return field.Int(), true
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int64(field.Uint()), true
		case reflect.String:
			return field.String(), true
		}
	}
	return nil, false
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

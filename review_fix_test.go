package panelkit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
)

// pointerPKModel has a pointer primary key (*int64) to exercise M7.
type pointerPKModel struct {
	ID    *int64 `json:"id"`
	Title string `json:"title"`
}

func TestRespondRecordErrorNotFound(t *testing.T) {
	resp := respondRecordError(&db.NotFoundError{Table: "articles"})
	if resp.Status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.Status)
	}
	body := decodeResponseBody(t, resp)
	if body["message"] != "record not found" || body["error"] != "record not found" {
		t.Fatalf("envelope = %#v, want message=error=record not found", body)
	}
}

func TestRespondRecordErrorOtherDBError(t *testing.T) {
	resp := respondRecordError(fmt.Errorf("connection refused"))
	if resp.Status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", resp.Status)
	}
	// web.Fail delegates to framework negotiation; only the status is asserted
	// here to avoid depending on the exact non-JSON body shape.
}

func TestValidateRejectsNegativeMaxListRows(t *testing.T) {
	res := NewResource[articleModel]("articles", "articles").
		AllowCreate("title").
		MaxListRows(-1).
		Build()
	if err := res.Validate(); err == nil {
		t.Fatal("expected negative MaxListRows to fail validation")
	} else if !strings.Contains(err.Error(), "MaxListRows") {
		t.Fatalf("error = %v, want MaxListRows mention", err)
	}

	// Zero (default) is still valid.
	res2 := NewResource[articleModel]("articles", "articles").
		AllowCreate("title").
		MaxListRows(0).
		Build()
	if err := res2.Validate(); err != nil {
		t.Fatalf("MaxListRows 0 should be valid: %v", err)
	}

	// Positive is valid.
	res3 := NewResource[articleModel]("articles", "articles").
		AllowCreate("title").
		MaxListRows(10).
		Build()
	if err := res3.Validate(); err != nil {
		t.Fatalf("MaxListRows 10 should be valid: %v", err)
	}
}

func TestBulkIDsDeduplicatesIDs(t *testing.T) {
	res := validatedArticle(t)
	// Same id repeated across different representations must collapse.
	ids, err := bulkIDs(res, map[string]any{"ids": []any{float64(1), json.Number("1"), "1", float64(2), "2", "2"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 deduplicated ids, got %d: %#v", len(ids), ids)
	}
	// Order of first occurrence preserved.
	if got, ok := ids[0].(int64); !ok || got != 1 {
		t.Fatalf("first id = %#v (%T), want int64(1)", ids[0], ids[0])
	}
	if got, ok := ids[1].(int64); !ok || got != 2 {
		t.Fatalf("second id = %#v (%T), want int64(2)", ids[1], ids[1])
	}
}

func TestRecordByRouteIDSupportsPointerPK(t *testing.T) {
	res := NewResource[pointerPKModel]("pointer_pks", "pointer_pks").
		PrimaryKey("id").
		AllowCreate("title").
		Build()
	if err := res.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if res.PrimaryKey != "id" {
		t.Fatalf("primary key = %q", res.PrimaryKey)
	}

	ctx := db.Unavailable(nil).Context(context.Background())
	q, err := recordByRouteID[pointerPKModel](res, "7")
	if err != nil {
		t.Fatalf("recordByRouteID: %v", err)
	}
	sql, args, err := q.ToSQL(ctx)
	if err != nil {
		t.Fatalf("ToSQL: %v", err)
	}
	if !strings.Contains(sql, "id") || len(args) != 1 {
		t.Fatalf("pointer lookup SQL = %s args = %#v", sql, args)
	}
	if _, ok := args[0].(*int64); !ok {
		t.Fatalf("expected *int64 arg for pointer PK, got %T (%#v)", args[0], args[0])
	}
}

func TestRowKeyValueSupportsPointerPK(t *testing.T) {
	idVal := int64(9)
	res := NewResource[pointerPKModel]("pointer_pks", "pointer_pks").
		PrimaryKey("id").
		AllowCreate("title").
		Build()
	if err := res.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	key, ok := res.rowKeyValue(&pointerPKModel{ID: &idVal})
	if !ok {
		t.Fatal("missing pointer row key")
	}
	if got, ok := key.(int64); !ok || got != 9 {
		t.Fatalf("row key = %#v (%T), want int64(9)", key, key)
	}
	if encoded := encodeCursorValue(key); encoded != EncodeCursor(9) {
		t.Fatalf("encoded cursor = %q", encoded)
	}
}

func TestCursorKeyValueSupportsPointerPK(t *testing.T) {
	res := NewResource[pointerPKModel]("pointer_pks", "pointer_pks").
		PrimaryKey("id").
		AllowCreate("title").
		Build()
	if err := res.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	key, err := res.cursorKeyValue(EncodeCursor(42))
	if err != nil {
		t.Fatalf("cursorKeyValue: %v", err)
	}
	if got, ok := key.(int64); !ok || got != 42 {
		t.Fatalf("cursor key = %#v (%T), want int64(42)", key, key)
	}
}

func TestCursorHasMoreFalseWhenNextCursorEmpty(t *testing.T) {
	// Regression for M3: keys that cannot produce a decodable cursor must
	// encode to an empty value so the handler suppresses has_more.
	cases := []struct {
		name  string
		value any
	}{
		{"unsupported type", struct{}{}},
		{"zero int64", int64(0)},
		{"negative int64", int64(-7)},
		{"empty string", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if encoded := encodeCursorValue(tc.value); encoded != "" {
				t.Fatalf("invalid key %#v encoded to %q, want empty", tc.value, encoded)
			}
		})
	}

	if encoded := encodeCursorValue(int64(42)); encoded == "" {
		t.Fatal("valid int64 key should encode")
	}
	if encoded := encodeCursorValue("slug-42"); encoded == "" {
		t.Fatal("valid string key should encode")
	}
}

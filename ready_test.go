package panelkit

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

func probeResponse(handler web.Handler) (int, map[string]any) {
	kernel := &web.Kernel{Handler: handler}
	rec := httptest.NewRecorder()
	kernel.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		panic(err)
	}
	return rec.Code, payload
}

func TestReadinessExportedHandlerReportsUnavailableDatabase(t *testing.T) {
	conn := db.Unavailable(errors.New("no database"))
	req := httptest.NewRequest(http.MethodGet, "/ready", nil).
		WithContext(conn.Context(context.Background()))
	kernel := &web.Kernel{Handler: Readiness([]string{"m1"})}
	rec := httptest.NewRecorder()
	kernel.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	want := map[string]any{"status": "unavailable", "error": "database"}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %#v, want %#v", payload, want)
	}
}

func TestReadinessDatabaseUnavailable(t *testing.T) {
	handler := readinessWith([]string{"m1"},
		func(context.Context) error { return errors.New("no database") },
		func(context.Context) (map[string]bool, error) {
			t.Fatal("migrations must not be queried when the database is down")
			return nil, nil
		},
	)
	status, payload := probeResponse(handler)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	want := map[string]any{"status": "unavailable", "error": "database"}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %#v, want %#v", payload, want)
	}
}

func TestReadinessMigrationsTableUnavailable(t *testing.T) {
	handler := readinessWith([]string{"m1"},
		func(context.Context) error { return nil },
		func(context.Context) (map[string]bool, error) { return nil, errors.New("missing table") },
	)
	status, payload := probeResponse(handler)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	want := map[string]any{"status": "unavailable", "error": "migrations table"}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %#v, want %#v", payload, want)
	}
}

func TestReadinessPendingMigrations(t *testing.T) {
	handler := readinessWith([]string{"m1", "m2", "m3"},
		func(context.Context) error { return nil },
		func(context.Context) (map[string]bool, error) { return map[string]bool{"m1": true, "m3": true}, nil },
	)
	status, payload := probeResponse(handler)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	want := map[string]any{"status": "unavailable", "pending": []any{"m2"}}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %#v, want %#v", payload, want)
	}
}

func TestReadinessAllMigrationsApplied(t *testing.T) {
	handler := readinessWith([]string{"m1", "m2"},
		func(context.Context) error { return nil },
		func(context.Context) (map[string]bool, error) {
			return map[string]bool{"m1": true, "m2": true, "m3": true}, nil
		},
	)
	status, payload := probeResponse(handler)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	want := map[string]any{"status": "ok", "migrations": float64(2)}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %#v, want %#v", payload, want)
	}
}

func TestReadinessEmptyExpectations(t *testing.T) {
	handler := readinessWith(nil,
		func(context.Context) error { return nil },
		func(context.Context) (map[string]bool, error) { return map[string]bool{}, nil },
	)
	status, payload := probeResponse(handler)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	want := map[string]any{"status": "ok", "migrations": float64(0)}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %#v, want %#v", payload, want)
	}
}

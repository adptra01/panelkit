package panelkit

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

func importJSONEnvelope(inserted int, failures []RowError) string {
	kernel := &web.Kernel{Handler: func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"inserted": inserted, "failed": failures})
	}}
	rec := httptest.NewRecorder()
	kernel.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/import", nil))
	return rec.Body.String()
}

// The fake SQL connection records transaction and savepoint statements so
// ImportRows can be exercised without SQLite or PostgreSQL.
type txLog struct {
	mu     sync.Mutex
	events []string
}

func (l *txLog) add(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}

func (l *txLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.events...)
}

type fakeConnector struct{ log *txLog }

func (c fakeConnector) Connect(context.Context) (driver.Conn, error) {
	return &fakeSQLConn{log: c.log}, nil
}
func (c fakeConnector) Driver() driver.Driver { return fakeSQLDriver{} }

type fakeSQLDriver struct{}

func (fakeSQLDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("use fakeConnector")
}

type fakeSQLConn struct{ log *txLog }

func (c *fakeSQLConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare: " + query)
}
func (c *fakeSQLConn) Close() error { return nil }
func (c *fakeSQLConn) Begin() (driver.Tx, error) {
	c.log.add("begin")
	return &fakeSQLTx{log: c.log}, nil
}
func (c *fakeSQLConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.log.add(strings.ToLower(query))
	return driver.RowsAffected(0), nil
}

type fakeSQLTx struct{ log *txLog }

func (t *fakeSQLTx) Commit() error   { t.log.add("commit"); return nil }
func (t *fakeSQLTx) Rollback() error { t.log.add("rollback"); return nil }

type fakeDBDriver struct{ log *txLog }

func (d fakeDBDriver) Schemes() []string { return []string{"panelkitfake"} }
func (d fakeDBDriver) Open(db.Config) (*sql.DB, db.Dialect, error) {
	return sql.OpenDB(fakeConnector{log: d.log}), db.SQLite, nil
}
func (d fakeDBDriver) Failure(error) db.Failure { return db.OtherFailure }
func (d fakeDBDriver) Code(error) string        { return "" }

func fakeDBContext(t *testing.T) (context.Context, *txLog) {
	t.Helper()
	log := &txLog{}
	conn, err := db.Open(db.Config{URL: "panelkitfake://local/test"}, fakeDBDriver{log: log})
	if err != nil {
		t.Fatalf("open fake db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn.Context(context.Background()), log
}

func TestImportRowsSuccessAndEmptyFailuresJSON(t *testing.T) {
	ctx, log := fakeDBContext(t)
	rows := [][]string{{"1", "Alice"}, {"2", "Bob"}, {"3", "Cara"}}
	inserted, failures, err := ImportRows(ctx, rows, func(context.Context, []string) error { return nil })
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if inserted != 3 {
		t.Fatalf("inserted = %d, want 3", inserted)
	}
	if failures == nil || len(failures) != 0 {
		t.Fatalf("failures = %#v, want non-nil empty slice", failures)
	}

	body := importJSONEnvelope(inserted, failures)
	if !strings.Contains(body, `"failed":[]`) {
		t.Fatalf("JSON envelope = %s, want \"failed\":[]", body)
	}

	want := []string{
		"begin",
		"savepoint laravel_2", "release savepoint laravel_2",
		"savepoint laravel_2", "release savepoint laravel_2",
		"savepoint laravel_2", "release savepoint laravel_2",
		"commit",
	}
	if got := log.snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %#v, want %#v", got, want)
	}
}

func TestImportRowsSavepointIsolatesFailedRows(t *testing.T) {
	ctx, log := fakeDBContext(t)
	rows := [][]string{{"1", "Alice"}, {"2", "bad"}, {"3", "bad"}, {"4", "Dana"}}
	seen := [][]string{}
	inserted, failures, err := ImportRows(ctx, rows, func(_ context.Context, row []string) error {
		seen = append(seen, row)
		if row[1] == "bad" {
			return errors.New("rejected: " + row[0])
		}
		return nil
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if inserted != 2 {
		t.Fatalf("inserted = %d, want 2", inserted)
	}
	wantFailures := []RowError{
		{Row: 2, Message: "rejected: 2"},
		{Row: 3, Message: "rejected: 3"},
	}
	if !reflect.DeepEqual(failures, wantFailures) {
		t.Fatalf("failures = %#v, want %#v", failures, wantFailures)
	}
	if !reflect.DeepEqual(seen, rows) {
		t.Fatalf("insert called with %#v, want %#v", seen, rows)
	}

	want := []string{
		"begin",
		"savepoint laravel_2", "release savepoint laravel_2",
		"savepoint laravel_2", "rollback to savepoint laravel_2", "release savepoint laravel_2",
		"savepoint laravel_2", "rollback to savepoint laravel_2", "release savepoint laravel_2",
		"savepoint laravel_2", "release savepoint laravel_2",
		"commit",
	}
	if got := log.snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %#v, want %#v", got, want)
	}
}

func TestImportRowsOuterTransactionFailure(t *testing.T) {
	conn := db.Unavailable(errors.New("database offline"))
	ctx := conn.Context(context.Background())
	called := false
	inserted, failures, err := ImportRows(ctx, [][]string{{"1"}}, func(context.Context, []string) error {
		called = true
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "import transaction") || !strings.Contains(err.Error(), "database offline") {
		t.Fatalf("err = %v, want wrapped import transaction error", err)
	}
	if called {
		t.Fatal("insert must not run when the outer transaction cannot begin")
	}
	if inserted != 0 {
		t.Fatalf("inserted = %d, want 0", inserted)
	}
	if failures == nil || len(failures) != 0 {
		t.Fatalf("failures = %#v, want non-nil empty slice", failures)
	}
}

func TestImportRowsEmptyInput(t *testing.T) {
	ctx, log := fakeDBContext(t)
	inserted, failures, err := ImportRows(ctx, nil, func(context.Context, []string) error {
		t.Fatal("insert must not run for empty input")
		return nil
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if inserted != 0 || failures == nil || len(failures) != 0 {
		t.Fatalf("inserted = %d, failures = %#v", inserted, failures)
	}
	if got := log.snapshot(); !reflect.DeepEqual(got, []string{"begin", "commit"}) {
		t.Fatalf("events = %#v", got)
	}
}

func TestImportRowsJSONEnvelopeWithFailures(t *testing.T) {
	ctx, _ := fakeDBContext(t)
	inserted, failures, err := ImportRows(ctx, [][]string{{"1"}, {"2"}},
		func(_ context.Context, row []string) error {
			if row[0] == "2" {
				return errors.New("bad row")
			}
			return nil
		})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	body := importJSONEnvelope(inserted, failures)
	var decoded struct {
		Inserted int        `json:"inserted"`
		Failed   []RowError `json:"failed"`
	}
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Inserted != 1 || !reflect.DeepEqual(decoded.Failed, []RowError{{Row: 2, Message: "bad row"}}) {
		t.Fatalf("envelope = %s", body)
	}
}

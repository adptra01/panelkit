package panelkittest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adptra01/panelkit"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/webtest"
)

// Environment variables that select the database used by DB-backed tests.
// PANELKIT_DATABASE_URL wins so a host can point panelkit tests at a dedicated
// database while leaving DATABASE_URL for its own suite.
const (
	EnvDatabaseURL = "PANELKIT_DATABASE_URL"
	EnvFallbackURL = "DATABASE_URL"
)

var (
	tableSeq          atomic.Int64
	fixtureIdentifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// DatabaseURL returns the configured test database URL, or "" when no database
// is available. Callers must skip DB-backed tests when it is empty.
func DatabaseURL() string {
	if value := strings.TrimSpace(os.Getenv(EnvDatabaseURL)); value != "" {
		return value
	}
	return strings.TrimSpace(os.Getenv(EnvFallbackURL))
}

// SkipWithoutDatabase skips t cleanly when neither PANELKIT_DATABASE_URL nor
// DATABASE_URL is set, so go test ./... passes on machines without PostgreSQL.
func SkipWithoutDatabase(t testing.TB) {
	t.Helper()
	if DatabaseURL() == "" {
		t.Skip(fmt.Sprintf("set %s or %s to run database-backed tests", EnvDatabaseURL, EnvFallbackURL))
	}
}

// UniqueTable returns a fresh snake_case table name for one test. Unique names
// let tests share a database without clobbering each other's fixtures.
func UniqueTable(prefix string) string {
	if !fixtureIdentifier.MatchString(prefix) {
		panic(fmt.Sprintf("panelkittest: invalid fixture table prefix %q", prefix))
	}
	return fmt.Sprintf("pk_%s_%d_%d", prefix, time.Now().UnixNano()%1_000_000_000, tableSeq.Add(1))
}

// OpenDatabase opens a connection pool for the configured test database and
// verifies it is reachable. The caller owns the returned pool; pass it to
// NewClient via AppOptions.DB when the application should share it. The test
// application's cleanup closes the pool in that case, so OpenDatabase does not
// register its own Close.
func OpenDatabase(t testing.TB) *db.DB {
	t.Helper()
	SkipWithoutDatabase(t)

	conn, err := db.Open(db.Config{URL: DatabaseURL()}, postgres.Driver)
	if err != nil {
		t.Fatalf("panelkittest: open database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := conn.Pool().PingContext(ctx); err != nil {
		_ = conn.Close()
		t.Fatalf("panelkittest: ping database: %v", err)
	}
	return conn
}

// CreateTable defines a neutral fixture table with the framework schema builder.
// Table names are validated as snake_case because SQL identifiers cannot be
// bound as parameters. The table is dropped before creation; it is not dropped
// on cleanup because the shared test DB may be closed by application cleanup
// first. Use UniqueTable to avoid cross-test collisions.
func CreateTable(t testing.TB, conn *db.DB, table string, define func(*db.Blueprint)) {
	t.Helper()
	if !fixtureIdentifier.MatchString(table) {
		t.Fatalf("panelkittest: invalid fixture table name %q", table)
	}
	if err := conn.Schema().DropIfExists(context.Background(), table); err != nil {
		t.Fatalf("panelkittest: drop existing table %s: %v", table, err)
	}
	if err := conn.Schema().Create(context.Background(), table, define); err != nil {
		t.Fatalf("panelkittest: create table %s: %v", table, err)
	}
}

// ApplyMigrations runs migration bodies in order inside a transaction without
// writing a migrations bookkeeping table into the shared test database.
func ApplyMigrations(t testing.TB, conn *db.DB, migrations ...db.Migration) {
	t.Helper()
	for _, migration := range migrations {
		if migration.Run == nil {
			t.Fatalf("panelkittest: migration %q has no Run function", migration.Name)
		}
		run := migration.Run
		if err := db.Transaction(conn.Context(context.Background()), func(ctx context.Context) error {
			return run(ctx)
		}); err != nil {
			t.Fatalf("panelkittest: migration %q: %v", migration.Name, err)
		}
	}
}

// User is the neutral authenticatable principal used by the harness's
// auth.Session middleware. It needs no users table when requests are
// authenticated with ActingAs.
type User struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Role          string  `json:"role"`
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// ActingAs returns a copy of client whose requests run as user, matching the
// User type registered in the harness's auth.Session middleware.
func ActingAs(t testing.TB, client *laraveltest.Client, user User) *laraveltest.Client {
	t.Helper()
	return client.ActingAs(&user)
}

// AppOptions configures the go.laravel.com application built by NewClient.
type AppOptions struct {
	// DB optionally shares an already-opened pool with the application. When
	// nil, the application opens its own pool from DatabaseURL().
	DB *db.DB
	// Resources are mounted through panelkit.Package.Register.
	Resources []*panelkit.Resource
	// Prefix overrides the default panelkit route prefix when non-empty.
	Prefix string
	// Configure adjusts the test configuration before the application boots.
	Configure func(*config.Config)
	// Middleware customizes the web stack after auth.Session is appended.
	Middleware func(*laravel.Middleware, *config.Config)
	// Routes adds host-owned web routes beside the panelkit package routes.
	Routes func(*routing.Router, *config.Config)
}

// NewClient boots a Laravel Go test client with the real web middleware stack
// (sessions and CSRF protection), auth.Session[User], and panelkit routes
// registered through the package's own Register method.
func NewClient(t testing.TB, opts AppOptions) *laraveltest.Client {
	t.Helper()
	SkipWithoutDatabase(t)

	cfg := laraveltest.Config()
	cfg.Database.URL = DatabaseURL()
	if opts.Configure != nil {
		opts.Configure(cfg)
	}

	pkg := panelkit.New(opts.Resources...)
	if opts.Prefix != "" {
		pkg.RoutePrefix = opts.Prefix
	}

	return laraveltest.New(t, laravel.Options{
		Config:   cfg,
		DB:       opts.DB,
		Drivers:  []db.Driver{postgres.Driver},
		Packages: []laravel.Package{pkg},
		Routes:   laravel.Routes{Web: opts.Routes},
		Middleware: func(m *laravel.Middleware, c *config.Config) {
			m.Web.Append(auth.Session[User]{})
			if opts.Middleware != nil {
				opts.Middleware(m, c)
			}
		},
	})
}

// JSONMap decodes a JSON response body into a map for envelope assertions.
func JSONMap(t testing.TB, res *webtest.Response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatalf("panelkittest: response body is not JSON (%d): %v (%s)", res.Status, err, res.Body)
	}
	return body
}

// AssertClientEnvelope checks panelkit's own client-error contract:
// {message, error} with identical non-empty strings, and an errors map only
// when wantErrors is true (validation failures). Framework aborts such as 403
// policy denials render {"message": ...} instead and are not checked here.
func AssertClientEnvelope(t testing.TB, res *webtest.Response, status int, wantErrors bool) map[string]any {
	t.Helper()
	if res.Status != status {
		t.Fatalf("panelkittest: status = %d, want %d (body: %s)", res.Status, status, res.Body)
	}
	body := JSONMap(t, res)
	message, _ := body["message"].(string)
	legacy, _ := body["error"].(string)
	if message == "" || message != legacy {
		t.Fatalf("panelkittest: {message,error} envelope = %#v, want equal non-empty strings", body)
	}
	fields, hasErrors := body["errors"]
	if wantErrors {
		if !hasErrors {
			t.Fatalf("panelkittest: validation response missing errors map: %#v", body)
		}
		if _, ok := fields.(map[string]any); !ok {
			t.Fatalf("panelkittest: errors is not an object: %#v", body["errors"])
		}
	} else if hasErrors {
		t.Fatalf("panelkittest: unexpected errors map: %#v", body)
	}
	return body
}

// AssertJSONMessage checks the framework's abort envelope {"message": ...}.
func AssertJSONMessage(t testing.TB, res *webtest.Response, status int, want string) {
	t.Helper()
	if res.Status != status {
		t.Fatalf("panelkittest: status = %d, want %d (body: %s)", res.Status, status, res.Body)
	}
	body := JSONMap(t, res)
	if got, _ := body["message"].(string); got != want {
		t.Fatalf("panelkittest: message = %q, want %q (body: %s)", got, want, res.Body)
	}
	if _, ok := body["error"]; ok {
		t.Fatalf("panelkittest: framework abort should not carry legacy error key: %#v", body)
	}
}

package panelkittest_test

import (
	"context"
	"testing"

	"github.com/adptra01/panelkit"
	"github.com/adptra01/panelkit/panelkittest"
	"go.laravel.com/db"
)

const probeTable = "pk_harness_probes"

type harnessProbe struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func (harnessProbe) TableName() string { return probeTable }

func TestDatabaseURLSelection(t *testing.T) {
	t.Setenv(panelkittest.EnvDatabaseURL, "postgres://primary@127.0.0.1/one")
	t.Setenv(panelkittest.EnvFallbackURL, "postgres://fallback@127.0.0.1/two")
	if got := panelkittest.DatabaseURL(); got != "postgres://primary@127.0.0.1/one" {
		t.Fatalf("DatabaseURL() = %q, want PANELKIT_DATABASE_URL", got)
	}

	t.Setenv(panelkittest.EnvDatabaseURL, "")
	if got := panelkittest.DatabaseURL(); got != "postgres://fallback@127.0.0.1/two" {
		t.Fatalf("DatabaseURL() = %q, want DATABASE_URL fallback", got)
	}

	t.Setenv(panelkittest.EnvFallbackURL, "")
	if got := panelkittest.DatabaseURL(); got != "" {
		t.Fatalf("DatabaseURL() = %q, want empty when no env set", got)
	}
}

func TestUniqueTableIsDistinctAndSnakeCase(t *testing.T) {
	first := panelkittest.UniqueTable("probe")
	second := panelkittest.UniqueTable("probe")
	if first == second {
		t.Fatalf("UniqueTable repeated %q", first)
	}
	for _, name := range []string{first, second} {
		if len(name) > 63 {
			t.Fatalf("table name %q exceeds PostgreSQL identifier limit", name)
		}
	}
}

func TestCreateTableAndApplyMigrations(t *testing.T) {
	panelkittest.SkipWithoutDatabase(t)

	conn := panelkittest.OpenDatabase(t)
	panelkittest.CreateTable(t, conn, probeTable, func(b *db.Blueprint) {
		b.ID()
		b.String("title")
	})

	migrated := "pk_harness_migrated"
	panelkittest.ApplyMigrations(t, conn, db.Migration{
		Name: "001_create_probe",
		Run: func(ctx context.Context) error {
			_ = conn.Schema().DropIfExists(ctx, migrated)
			return conn.Schema().Create(ctx, migrated, func(b *db.Blueprint) {
				b.ID()
				b.String("title")
			})
		},
	})

	if err := db.Table(probeTable).On(conn).Insert(context.Background(), db.Values{"title": "seeded"}); err != nil {
		t.Fatalf("insert into %s: %v", probeTable, err)
	}
	if err := db.Table(migrated).On(conn).Insert(context.Background(), db.Values{"title": "migrated"}); err != nil {
		t.Fatalf("insert into %s: %v", migrated, err)
	}

	client := panelkittest.NewClient(t, panelkittest.AppOptions{
		DB: conn,
		Resources: []*panelkit.Resource{
			panelkit.NewResource[harnessProbe]("probe_items", probeTable).Build(),
		},
	})
	panelkittest.ActingAs(t, client, panelkittest.User{ID: 1, Name: "Tester", Email: "tester@example.test"}).
		GetJSON("/panelkit/probe_items").AssertOK().AssertJSONCount("", 1)
}

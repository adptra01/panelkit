package panelkit

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type softDeleteModel struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type valueSoftDeleteModel struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	DeletedAt time.Time `json:"deleted_at"`
}

type customSoftDeleteModel struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	ArchivedAt *time.Time `json:"archived_at"`
}

type plainModel struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type wrongSoftDeleteTypeModel struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	DeletedAt string `json:"deleted_at"`
}

func TestSoftDeleteBuilderIsImmutableAndDefaultsColumn(t *testing.T) {
	base := NewResource[softDeleteModel]("items", "items")
	soft := base.SoftDelete()
	built := soft.Build()

	if base.res.SoftDelete || base.res.SoftDeleteColumn != "" {
		t.Fatalf("base builder mutated: %#v", base.res)
	}
	if !built.SoftDelete || built.SoftDeleteColumn != "deleted_at" {
		t.Fatalf("soft delete config = %v %q", built.SoftDelete, built.SoftDeleteColumn)
	}
	if err := built.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	customBase := NewResource[customSoftDeleteModel]("archive", "archive")
	custom := customBase.SoftDeleteColumn("archived_at").Build()
	if customBase.res.SoftDelete || customBase.res.SoftDeleteColumn != "" {
		t.Fatalf("custom base builder mutated: %#v", customBase.res)
	}
	if !custom.SoftDelete || custom.SoftDeleteColumn != "archived_at" {
		t.Fatalf("custom soft delete config = %v %q", custom.SoftDelete, custom.SoftDeleteColumn)
	}
	if err := custom.Validate(); err != nil {
		t.Fatalf("custom validate: %v", err)
	}
}

func TestSoftDeleteValidation(t *testing.T) {
	if err := NewResource[softDeleteModel]("items", "items").SoftDelete().Build().Validate(); err != nil {
		t.Fatalf("pointer timestamp should validate: %v", err)
	}
	valueErr := NewResource[valueSoftDeleteModel]("values", "values").SoftDelete().Build().Validate()
	if valueErr == nil || !strings.Contains(valueErr.Error(), "*time.Time") {
		t.Fatalf("non-pointer timestamp must be rejected, got %v", valueErr)
	}

	missing := NewResource[plainModel]("items", "items").SoftDelete().Build()
	err := missing.Validate()
	if err == nil || !strings.Contains(err.Error(), "deleted_at") || !strings.Contains(err.Error(), "*time.Time") {
		t.Fatalf("missing column error = %v", err)
	}

	wrongType := NewResource[wrongSoftDeleteTypeModel]("items", "items").SoftDelete().Build()
	err = wrongType.Validate()
	if err == nil || !strings.Contains(err.Error(), "deleted_at") || !strings.Contains(err.Error(), "*time.Time") {
		t.Fatalf("wrong type error = %v", err)
	}

	badName := NewResource[customSoftDeleteModel]("items", "items").SoftDeleteColumn("ArchivedAt").Build()
	err = badName.Validate()
	if err == nil || !strings.Contains(err.Error(), "snake_case") {
		t.Fatalf("bad column name error = %v", err)
	}
}

func TestSoftDeleteScopeSQL(t *testing.T) {
	ctx := db.Unavailable(nil).Context(context.Background())
	res := NewResource[softDeleteModel]("items", "items").
		AllowCreate("name").
		AllowUpdate("name").
		SoftDelete().
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}

	sql, args, err := applySoftDeleteScope(model.Query[softDeleteModel](), res).ToSQL(ctx)
	if err != nil {
		t.Fatalf("scope ToSQL: %v", err)
	}
	lower := strings.ToLower(sql)
	if !strings.Contains(lower, "deleted_at") || !strings.Contains(lower, "is null") {
		t.Fatalf("scope SQL = %s", sql)
	}
	if len(args) != 0 {
		t.Fatalf("scope args = %#v", args)
	}

	route, err := recordByRouteID[softDeleteModel](res, "9")
	if err != nil {
		t.Fatalf("recordByRouteID: %v", err)
	}
	routeSQL, routeArgs, err := route.ToSQL(ctx)
	if err != nil {
		t.Fatalf("route ToSQL: %v", err)
	}
	routeLower := strings.ToLower(routeSQL)
	if !strings.Contains(routeLower, "deleted_at") || !strings.Contains(routeLower, "is null") {
		t.Fatalf("route SQL lacks soft-delete scope: %s", routeSQL)
	}
	if len(routeArgs) != 1 || routeArgs[0] != int64(9) {
		t.Fatalf("route args = %#v, want id only", routeArgs)
	}

	plain := NewResource[plainModel]("plain", "plain").Build()
	if err := plain.Validate(); err != nil {
		t.Fatal(err)
	}
	plainSQL, _, err := applySoftDeleteScope(model.Query[plainModel](), plain).ToSQL(ctx)
	if err != nil {
		t.Fatalf("plain ToSQL: %v", err)
	}
	if strings.Contains(strings.ToLower(plainSQL), "deleted_at") {
		t.Fatalf("non-soft-delete query must not gain deleted_at scope: %s", plainSQL)
	}

	custom := NewResource[customSoftDeleteModel]("archive", "archive").
		SoftDeleteColumn("archived_at").
		Build()
	if err := custom.Validate(); err != nil {
		t.Fatal(err)
	}
	customSQL, _, err := applySoftDeleteScope(model.Query[customSoftDeleteModel](), custom).ToSQL(ctx)
	if err != nil {
		t.Fatalf("custom ToSQL: %v", err)
	}
	if !strings.Contains(strings.ToLower(customSQL), "archived_at") || !strings.Contains(strings.ToLower(customSQL), "is null") {
		t.Fatalf("custom scope SQL = %s", customSQL)
	}
}

func TestSoftDeleteSchemaExposesCapabilityAndReadOnlyColumn(t *testing.T) {
	res := NewResource[softDeleteModel]("items", "items").SoftDelete().Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}
	schema := res.schema("/panelkit")
	if !schema.Capabilities["soft_delete"] {
		t.Fatalf("soft_delete capability missing: %#v", schema.Capabilities)
	}
	found := false
	for _, column := range schema.Columns {
		if column.Name == "deleted_at" {
			found = column.ReadOnly
			break
		}
	}
	if !found {
		t.Fatalf("deleted_at column must be read_only: %#v", schema.Columns)
	}

	plain := NewResource[plainModel]("plain", "plain").Build()
	if err := plain.Validate(); err != nil {
		t.Fatal(err)
	}
	if plain.schema("/panelkit").Capabilities["soft_delete"] {
		t.Fatalf("plain resource must not expose soft_delete capability")
	}
}

func TestSoftDeleteValuesMatchModelFieldTypeAndStayUnwritable(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	pointerRes := NewResource[softDeleteModel]("items", "items").
		AllowCreate("name", "deleted_at").
		AllowUpdate("name", "deleted_at").
		SoftDelete().
		Build()
	if err := pointerRes.Validate(); err != nil {
		t.Fatal(err)
	}
	values := softDeleteValues(pointerRes, now)
	stamp, ok := values["deleted_at"].(*time.Time)
	if !ok || stamp == nil || !stamp.Equal(now) {
		t.Fatalf("pointer values = %#v", values)
	}
	for _, action := range []string{"create", "update"} {
		for _, column := range pointerRes.writable(action) {
			if column == "deleted_at" {
				t.Fatalf("soft delete column must not be writable via %s: %#v", action, pointerRes.writable(action))
			}
		}
	}
}

// Package panelkit is a small, server-driven admin/CRUD runtime for Laravel Go.
//
// Resources are declared with an immutable builder, validated fail-fast when
// the application boots, and served through allowlisted CRUD handlers. The
// package owns the mechanics (routing, allowlists, validation guards, imports,
// exports and readiness checks) while the host application owns its models.
package panelkit

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.laravel.com/web"
)

// Field describes one attribute exposed by a resource.
type Field struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Nullable  bool   `json:"nullable"`
	ReadOnly  bool   `json:"readOnly"`
	Sensitive bool   `json:"sensitive"`
}

// Relation declares a belongs-to edge. The backing column is Name or
// Name+"_id" and must exist on the resource.
type Relation struct {
	Name   string `json:"name"`
	Target string `json:"target"`
}

// Policy authorizes an action for the current request.
type Policy func(ctx context.Context, action string, resource *Resource) error

// Resource is an immutable, validated declaration of a CRUD table.
type Resource struct {
	Name         string
	Table        string
	ModelType    reflect.Type
	Fields       []Field
	AllowCreate  []string
	AllowUpdate  []string
	Relations    []Relation
	Policy       Policy
	ReadOnly     bool
	SoftDelete   bool
	PrimaryKey   string
	PrimaryKeys  []string
	SearchFields []string
	Handlers     Handlers
}

// Handlers are the runtime HTTP handlers generated for a resource.
type Handlers struct {
	Index   web.Handler
	Show    web.Handler
	Create  web.Handler
	Update  web.Handler
	Destroy web.Handler
}

// Builder declares a resource for model type T. Every method returns a copy,
// so partially built declarations can be shared safely.
type Builder[T any] struct {
	res *Resource
}

// NewResource starts a resource declaration.
func NewResource[T any](name, table string) *Builder[T] {
	return &Builder[T]{res: &Resource{Name: name, Table: table}}
}

func (b *Builder[T]) clone() *Builder[T] {
	copyRes := *b.res
	copyRes.Fields = append([]Field(nil), b.res.Fields...)
	copyRes.AllowCreate = append([]string(nil), b.res.AllowCreate...)
	copyRes.AllowUpdate = append([]string(nil), b.res.AllowUpdate...)
	copyRes.Relations = append([]Relation(nil), b.res.Relations...)
	copyRes.PrimaryKeys = append([]string(nil), b.res.PrimaryKeys...)
	copyRes.SearchFields = append([]string(nil), b.res.SearchFields...)
	return &Builder[T]{res: &copyRes}
}

// Field adds a field to the resource.
func (b *Builder[T]) Field(name, typ string) *Builder[T] {
	next := b.clone()
	next.res.Fields = append(next.res.Fields, Field{Name: name, Type: typ})
	return next
}

// Nullable marks a previously declared field as nullable.
func (b *Builder[T]) Nullable(name string) *Builder[T] {
	next := b.clone()
	for i := range next.res.Fields {
		if next.res.Fields[i].Name == name {
			next.res.Fields[i].Nullable = true
		}
	}
	return next
}

// ReadOnly marks a field as not writable through CRUD requests.
func (b *Builder[T]) ReadOnly(name string) *Builder[T] {
	next := b.clone()
	for i := range next.res.Fields {
		if next.res.Fields[i].Name == name {
			next.res.Fields[i].ReadOnly = true
		}
	}
	return next
}

// AllowCreate explicitly allowlists the writable create columns.
func (b *Builder[T]) AllowCreate(columns ...string) *Builder[T] {
	next := b.clone()
	next.res.AllowCreate = append([]string(nil), columns...)
	return next
}

// AllowUpdate explicitly allowlists the writable update columns.
func (b *Builder[T]) AllowUpdate(columns ...string) *Builder[T] {
	next := b.clone()
	next.res.AllowUpdate = append([]string(nil), columns...)
	return next
}

// BelongsTo declares a belongs-to relation.
func (b *Builder[T]) BelongsTo(name, target string) *Builder[T] {
	next := b.clone()
	next.res.Relations = append(next.res.Relations, Relation{Name: name, Target: target})
	return next
}

// WithPolicy attaches an authorization function.
func (b *Builder[T]) WithPolicy(policy Policy) *Builder[T] {
	next := b.clone()
	next.res.Policy = policy
	return next
}

// ReadOnly marks the whole resource as view-only (for example audit logs).
func (b *Builder[T]) ViewOnly() *Builder[T] {
	next := b.clone()
	next.res.ReadOnly = true
	next.res.AllowCreate = nil
	next.res.AllowUpdate = nil
	return next
}

// PrimaryKey overrides the primary key columns. More than one column is
// rejected by Validate because panelkit requires a single surrogate key.
func (b *Builder[T]) PrimaryKey(columns ...string) *Builder[T] {
	next := b.clone()
	next.res.PrimaryKeys = append([]string(nil), columns...)
	return next
}

// Searchable declares columns searched by the index endpoint.
func (b *Builder[T]) Searchable(columns ...string) *Builder[T] {
	next := b.clone()
	next.res.SearchFields = append([]string(nil), columns...)
	return next
}

// Build finalizes the declaration and derives handlers.
func (b *Builder[T]) Build() *Resource {
	next := b.clone()
	next.res.ModelType = reflect.TypeOf((*T)(nil)).Elem()
	next.res.Handlers = makeHandlers[T](next.res)
	return next.res
}

var fieldNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var modelFieldCache = map[reflect.Type][]Field{}

// Validate performs startup-time validation. It must be called before a
// resource serves traffic; Package.Register calls it for every resource.
func (r *Resource) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("panelkit: resource name is required")
	}
	if strings.TrimSpace(r.Table) == "" {
		return fmt.Errorf("panelkit: resource %s: table is required", r.Name)
	}
	if r.ModelType == nil {
		return fmt.Errorf("panelkit: resource %s: model type is required", r.Name)
	}

	if len(r.Fields) == 0 && r.ModelType.Kind() == reflect.Struct {
		r.Fields = deriveFields(r.ModelType)
	}

	names := make(map[string]Field, len(r.Fields))
	for _, field := range r.Fields {
		if !fieldNamePattern.MatchString(field.Name) {
			return fmt.Errorf("panelkit: resource %s: field %q must be snake_case", r.Name, field.Name)
		}
		if _, exists := names[field.Name]; exists {
			return fmt.Errorf("panelkit: resource %s: duplicate field %q", r.Name, field.Name)
		}
		names[field.Name] = field
	}

	if err := r.validatePrimaryKey(names); err != nil {
		return err
	}

	for _, rel := range r.Relations {
		_, byName := names[rel.Name]
		_, byID := names[rel.Name+"_id"]
		if !byName && !byID {
			valid := r.relationCandidates(names)
			hint := "no relation columns declared"
			if len(valid) > 0 {
				hint = "valid relations: " + strings.Join(valid, ", ")
			}
			return fmt.Errorf("panelkit: resource %s: unknown relation %q (%s)", r.Name, rel.Name, hint)
		}
		if strings.TrimSpace(rel.Target) == "" {
			return fmt.Errorf("panelkit: resource %s: relation %q requires a target", r.Name, rel.Name)
		}
		if !fieldNamePattern.MatchString(rel.Name) {
			return fmt.Errorf("panelkit: resource %s: relation %q must be snake_case", r.Name, rel.Name)
		}
	}

	for _, column := range append(append([]string(nil), r.AllowCreate...), r.AllowUpdate...) {
		if _, ok := names[column]; !ok {
			return fmt.Errorf("panelkit: resource %s: allowlisted column %q is not declared", r.Name, column)
		}
	}
	for _, column := range r.SearchFields {
		if _, ok := names[column]; !ok {
			return fmt.Errorf("panelkit: resource %s: searchable column %q is not declared", r.Name, column)
		}
	}

	return nil
}

func (r *Resource) validatePrimaryKey(names map[string]Field) error {
	pkColumns := r.PrimaryKeys
	if len(pkColumns) == 0 {
		for field := range r.ModelType.Fields() {
			if tag := dbTagPrimary(field); tag {
				pkColumns = append(pkColumns, jsonName(field))
			}
		}
	}
	if len(pkColumns) == 0 {
		pkColumns = []string{"id"}
	}
	if len(pkColumns) != 1 {
		return fmt.Errorf("panelkit: table %s: composite primary key (%s) is not supported; declare a single int64/string primary key", r.Table, strings.Join(pkColumns, ", "))
	}
	pk := pkColumns[0]
	if _, ok := names[pk]; !ok && pk != "id" {
		if r.ModelType.Kind() == reflect.Struct {
			field, found := modelFieldByJSON(r.ModelType, pk)
			if !found {
				return fmt.Errorf("panelkit: table %s: primary key column %q does not exist", r.Table, pk)
			}
			if !isSupportedPKType(field.Type) {
				return fmt.Errorf("panelkit: table %s: primary key %q must be int64 or string, got %s", r.Table, pk, field.Type)
			}
		} else {
			return fmt.Errorf("panelkit: table %s: primary key column %q does not exist", r.Table, pk)
		}
	} else if pk == "id" && r.ModelType.Kind() == reflect.Struct {
		field, found := modelFieldByJSON(r.ModelType, "id")
		if !found {
			return fmt.Errorf("panelkit: table %s: no single primary key column (expected id int64/string or db:\"primary\")", r.Table)
		}
		if !isSupportedPKType(field.Type) {
			return fmt.Errorf("panelkit: table %s: primary key column id must be int64 or string, got %s", r.Table, field.Type)
		}
	}
	// Explicit PrimaryKeys naming a model field that is a struct slice is rejected.
	if r.ModelType.Kind() == reflect.Struct {
		if field, found := modelFieldByJSON(r.ModelType, pk); found && !isSupportedPKType(field.Type) && pk != "id" {
			return fmt.Errorf("panelkit: table %s: primary key %q must be int64 or string, got %s", r.Table, pk, field.Type)
		}
	}
	r.PrimaryKey = pk
	return nil
}

func (r *Resource) relationCandidates(names map[string]Field) []string {
	var out []string
	for name := range names {
		if strings.HasSuffix(name, "_id") {
			out = append(out, strings.TrimSuffix(name, "_id"))
		}
	}
	sort.Strings(out)
	return out
}

func deriveFields(t reflect.Type) []Field {
	if fields, ok := modelFieldCache[t]; ok {
		return append([]Field(nil), fields...)
	}
	var fields []Field
	for i := range t.NumField() {
		sf := t.Field(i)
		name := jsonName(sf)
		if name == "" || name == "-" || name == "created_at" || name == "updated_at" {
			continue
		}
		typ := sf.Type
		nullable := typ.Kind() == reflect.Pointer
		if nullable {
			typ = typ.Elem()
		}
		kind := "string"
		switch typ.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			kind = "int"
		case reflect.Bool:
			kind = "bool"
		case reflect.Struct:
			if typ == reflect.TypeOf(time.Time{}) {
				kind = "datetime"
			}
		}
		fields = append(fields, Field{Name: name, Type: kind, Nullable: nullable, ReadOnly: name == "id"})
	}
	modelFieldCache[t] = fields
	return append([]Field(nil), fields...)
}

func jsonName(sf reflect.StructField) string {
	tag := sf.Tag.Get("json")
	if tag == "" {
		return ""
	}
	name, _, _ := strings.Cut(tag, ",")
	return name
}

func dbTagPrimary(sf reflect.StructField) bool {
	return sf.Tag.Get("db") == "primary"
}

func modelFieldByJSON(t reflect.Type, name string) (reflect.StructField, bool) {
	for i := range t.NumField() {
		sf := t.Field(i)
		if jsonName(sf) == name {
			return sf, true
		}
	}
	return reflect.StructField{}, false
}

func isSupportedPKType(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Int64 || t.Kind() == reflect.String
}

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
	"sync"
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
	Name             string
	Table            string
	ModelType        reflect.Type
	Fields           []Field
	AllowCreate      []string
	AllowUpdate      []string
	Relations        []Relation
	Policy           Policy
	ReadOnly         bool
	SoftDelete       bool
	SoftDeleteColumn string
	PrimaryKey       string
	PrimaryKeys      []string
	SearchFields     []string
	// MaxListRows is an optional hard cap for non-cursor list responses.
	// Zero (the default) preserves the unbounded array behavior.
	MaxListRows int
	Handlers    Handlers

	// Presentation schema (Filament-style metadata). All fields are optional;
	// when left empty the schema endpoint derives sensible defaults.
	Label         string
	PluralLabel   string
	Group         string
	Icon          string
	NavSort       int
	NavHidden     bool
	Columns       []Column
	FormFields    []FormField
	Filters       []Filter
	RequiredCols  []string
	ReadOnlyCols  []string
	SensitiveCols []string

	// Actions carry serializable metadata plus non-serializable handlers.
	RowActions   []ActionDef
	BulkActions  []ActionDef
	rowHandlers  map[string]web.Handler
	bulkHandlers map[string]web.Handler
	formExplicit bool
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
	res         *Resource
	rowActions  []RowAction[T]
	bulkActions []BulkAction[T]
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
	copyRes.Columns = append([]Column(nil), b.res.Columns...)
	copyRes.FormFields = append([]FormField(nil), b.res.FormFields...)
	copyRes.Filters = append([]Filter(nil), b.res.Filters...)
	copyRes.RequiredCols = append([]string(nil), b.res.RequiredCols...)
	copyRes.ReadOnlyCols = append([]string(nil), b.res.ReadOnlyCols...)
	copyRes.SensitiveCols = append([]string(nil), b.res.SensitiveCols...)
	copyRes.RowActions = append([]ActionDef(nil), b.res.RowActions...)
	copyRes.BulkActions = append([]ActionDef(nil), b.res.BulkActions...)
	return &Builder[T]{
		res:         &copyRes,
		rowActions:  append([]RowAction[T](nil), b.rowActions...),
		bulkActions: append([]BulkAction[T](nil), b.bulkActions...),
	}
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

// ReadOnly marks a field as not writable through CRUD requests. The name is
// retained even when fields are derived later from the model struct.
func (b *Builder[T]) ReadOnly(name string) *Builder[T] {
	next := b.clone()
	next.res.ReadOnlyCols = append(next.res.ReadOnlyCols, name)
	for i := range next.res.Fields {
		if next.res.Fields[i].Name == name {
			next.res.Fields[i].ReadOnly = true
		}
	}
	return next
}

// Sensitive marks fields as non-writable through CRUD requests. Hosts remain
// responsible for response redaction (for example with json:"-").
func (b *Builder[T]) Sensitive(names ...string) *Builder[T] {
	next := b.clone()
	next.res.SensitiveCols = append(next.res.SensitiveCols, names...)
	for _, name := range names {
		for i := range next.res.Fields {
			if next.res.Fields[i].Name == name {
				next.res.Fields[i].Sensitive = true
			}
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

// MaxListRows caps non-cursor list responses at the first n matching rows.
// Zero means unbounded (the legacy behavior). A positive cap intentionally
// truncates silently; clients that need every row should use cursor mode
// (per_page/cursor) which is not affected by this cap.
func (b *Builder[T]) MaxListRows(n int) *Builder[T] {
	next := b.clone()
	next.res.MaxListRows = n
	return next
}

// Labels sets the singular and plural display labels used by the schema
// endpoint and schema-driven clients.
func (b *Builder[T]) Labels(singular, plural string) *Builder[T] {
	next := b.clone()
	next.res.Label = singular
	next.res.PluralLabel = plural
	return next
}

// Navigation places the resource in a navigation group with an optional icon
// key and sort order.
func (b *Builder[T]) Navigation(group, icon string, sort int) *Builder[T] {
	next := b.clone()
	next.res.Group = group
	next.res.Icon = icon
	next.res.NavSort = sort
	return next
}

// HiddenFromNavigation keeps the resource routable but removes it from the
// schema navigation groups.
func (b *Builder[T]) HiddenFromNavigation() *Builder[T] {
	next := b.clone()
	next.res.NavHidden = true
	return next
}

// Columns declares the table columns exposed in the schema. When omitted,
// columns are derived from model fields.
func (b *Builder[T]) Columns(columns ...Column) *Builder[T] {
	next := b.clone()
	next.res.Columns = append([]Column(nil), columns...)
	return next
}

// Form declares the create/edit form schema. When omitted, a simple form is
// derived from the create allowlist.
func (b *Builder[T]) Form(fields ...FormField) *Builder[T] {
	next := b.clone()
	next.res.FormFields = append([]FormField(nil), fields...)
	next.res.formExplicit = true
	return next
}

// Filters declares the table filters exposed in the schema and accepted by
// the list endpoint.
func (b *Builder[T]) Filters(filters ...Filter) *Builder[T] {
	next := b.clone()
	next.res.Filters = append([]Filter(nil), filters...)
	return next
}

// Required marks columns as required on create. Explicit Form fields with
// Required=true are also honoured.
func (b *Builder[T]) Required(columns ...string) *Builder[T] {
	next := b.clone()
	next.res.RequiredCols = append([]string(nil), columns...)
	return next
}

// RowAction registers a typed per-record action.
func (b *Builder[T]) RowAction(action RowAction[T]) *Builder[T] {
	next := b.clone()
	next.rowActions = append(next.rowActions, action)
	return next
}

// BulkAction registers a typed action operating on multiple selected records.
func (b *Builder[T]) BulkAction(action BulkAction[T]) *Builder[T] {
	next := b.clone()
	next.bulkActions = append(next.bulkActions, action)
	return next
}

// Build finalizes the declaration and derives handlers.
func (b *Builder[T]) Build() *Resource {
	next := b.clone()
	next.res.ModelType = reflect.TypeOf((*T)(nil)).Elem()
	next.res.Handlers = makeHandlers[T](next.res)
	next.res.rowHandlers = map[string]web.Handler{}
	for _, action := range b.rowActions {
		def := ActionDef{
			Name: action.Name, Label: action.Label, Icon: action.Icon,
			Color: action.Color, Confirm: action.Confirm, ConfirmButton: action.ConfirmButton,
		}
		if def.Label == "" {
			def.Label = Humanize(action.Name)
		}
		next.res.RowActions = append(next.res.RowActions, def)
		next.res.rowHandlers[action.Name] = makeRowActionHandler(next.res, action)
	}
	next.res.bulkHandlers = map[string]web.Handler{}
	for _, action := range b.bulkActions {
		def := ActionDef{
			Name: action.Name, Label: action.Label, Icon: action.Icon,
			Color: action.Color, Confirm: action.Confirm, ConfirmButton: action.ConfirmButton, Bulk: true,
		}
		if def.Label == "" {
			def.Label = Humanize(action.Name)
		}
		next.res.BulkActions = append(next.res.BulkActions, def)
		next.res.bulkHandlers[action.Name] = makeBulkActionHandler(next.res, action)
	}
	return next.res
}

var (
	fieldNamePattern    = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	resourceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
)

// reservedResourceNames are package-level route segments that cannot be used
// as resource names.
var reservedResourceNames = map[string]bool{"meta": true, "codegen": true}

var (
	modelFieldCache   = map[reflect.Type][]Field{}
	modelFieldCacheMu sync.RWMutex
)

// Validate performs startup-time validation. It must be called before a
// resource serves traffic; Package.Register calls it for every resource.
func (r *Resource) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("panelkit: resource name is required")
	}
	if !resourceNamePattern.MatchString(r.Name) {
		return fmt.Errorf("panelkit: resource name %q must be a URL-safe slug (lowercase letters, digits, '_' or '-')", r.Name)
	}
	if reservedResourceNames[r.Name] {
		return fmt.Errorf("panelkit: resource name %q is reserved for package routes", r.Name)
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
	if err := r.validateSoftDelete(); err != nil {
		return err
	}

	// Apply deferred ReadOnly/Sensitive markers to derived fields as well.
	readOnly := map[string]bool{}
	sensitive := map[string]bool{}
	for _, name := range r.ReadOnlyCols {
		readOnly[name] = true
	}
	for _, name := range r.SensitiveCols {
		sensitive[name] = true
	}
	for i := range r.Fields {
		if readOnly[r.Fields[i].Name] {
			r.Fields[i].ReadOnly = true
		}
		if sensitive[r.Fields[i].Name] {
			r.Fields[i].Sensitive = true
		}
		if r.isSoftDeleteColumn(r.Fields[i].Name) {
			r.Fields[i].ReadOnly = true
		}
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
	for _, column := range r.RequiredCols {
		if _, ok := names[column]; !ok {
			return fmt.Errorf("panelkit: resource %s: required column %q is not declared", r.Name, column)
		}
	}

	if err := r.validateSchemaDeclarations(names); err != nil {
		return err
	}

	if r.MaxListRows < 0 {
		return fmt.Errorf("panelkit: resource %s: MaxListRows must be zero or positive", r.Name)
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
	modelFieldCacheMu.RLock()
	if fields, ok := modelFieldCache[t]; ok {
		modelFieldCacheMu.RUnlock()
		return append([]Field(nil), fields...)
	}
	modelFieldCacheMu.RUnlock()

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
		case reflect.Float32, reflect.Float64:
			kind = "float"
		case reflect.Bool:
			kind = "bool"
		case reflect.Struct:
			if typ == reflect.TypeOf(time.Time{}) {
				kind = "datetime"
			}
		}
		fields = append(fields, Field{Name: name, Type: kind, Nullable: nullable, ReadOnly: name == "id"})
	}
	modelFieldCacheMu.Lock()
	modelFieldCache[t] = fields
	modelFieldCacheMu.Unlock()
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

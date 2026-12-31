package panelkit

import (
	"fmt"
	"reflect"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const defaultSoftDeleteColumn = "deleted_at"

// SoftDelete enables soft deletes using the default deleted_at timestamp
// column. The model must declare a matching *time.Time or time.Time field.
func (b *Builder[T]) SoftDelete() *Builder[T] {
	next := b.clone()
	next.res.SoftDelete = true
	if next.res.SoftDeleteColumn == "" {
		next.res.SoftDeleteColumn = defaultSoftDeleteColumn
	}
	return next
}

// SoftDeleteColumn enables soft deletes using a custom timestamp column name.
func (b *Builder[T]) SoftDeleteColumn(column string) *Builder[T] {
	next := b.clone()
	next.res.SoftDelete = true
	next.res.SoftDeleteColumn = column
	return next
}

func (r *Resource) softDeleteColumn() string {
	if r.SoftDeleteColumn != "" {
		return r.SoftDeleteColumn
	}
	return defaultSoftDeleteColumn
}

func (r *Resource) isSoftDeleteColumn(name string) bool {
	return r.SoftDelete && name == r.softDeleteColumn()
}

// validateSoftDelete checks that a soft-delete resource has a usable
// timestamp column on its model. It runs during fail-fast validation so bad
// declarations never reach a query builder panic.
func (r *Resource) validateSoftDelete() error {
	if !r.SoftDelete {
		return nil
	}
	column := r.softDeleteColumn()
	if !fieldNamePattern.MatchString(column) {
		return fmt.Errorf("panelkit: resource %s: soft delete column %q must be snake_case", r.Name, column)
	}
	r.SoftDeleteColumn = column
	if r.ModelType == nil || r.ModelType.Kind() != reflect.Struct {
		return fmt.Errorf("panelkit: resource %s: soft delete requires a struct model", r.Name)
	}
	field, found := modelFieldByJSON(r.ModelType, column)
	if !found {
		return fmt.Errorf("panelkit: resource %s: soft delete column %q does not exist on model %s (declare a *time.Time field tagged json:%q)", r.Name, column, r.ModelType, column)
	}
	// SoftDeletes() creates a nullable column, so only *time.Time can
	// represent both the active (NULL) and deleted (timestamp) states.
	if field.Type != reflect.TypeOf((*time.Time)(nil)) {
		return fmt.Errorf("panelkit: resource %s: soft delete column %q must be *time.Time (nullable), got %s", r.Name, column, field.Type)
	}
	return nil
}

// applySoftDeleteScope hides soft-deleted rows from reads unless a future
// explicit trashed mode opts back in.
func applySoftDeleteScope[T any](query *model.Builder[T], res *Resource) *model.Builder[T] {
	if !res.SoftDelete {
		return query
	}
	return query.WhereNull(res.softDeleteColumn())
}

// softDeleteValues builds the update map for model.Update. Validation
// guarantees the model field is *time.Time, matching the nullable column.
func softDeleteValues(res *Resource, now time.Time) db.Values {
	column := res.softDeleteColumn()
	stamp := now
	return db.Values{column: &stamp}
}

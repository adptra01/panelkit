package panelkit

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

// RowAction is a typed action available on a single record.
type RowAction[T any] struct {
	// Name is the URL segment and stable action identifier (snake_case).
	Name string
	// Label is shown by schema-driven clients. Defaults to Humanize(Name).
	Label string
	Icon  string
	Color string
	// Confirm, when non-empty, asks the client to confirm before running.
	Confirm       string
	ConfirmButton string
	// Handle performs the action. The returned value is serialized as
	// {"ok":true,"result":...}; a nil result yields {"ok":true}.
	Handle func(ctx context.Context, item *T, input map[string]any) (any, error)
}

// BulkAction is a typed action over a set of selected records.
type BulkAction[T any] struct {
	Name          string
	Label         string
	Icon          string
	Color         string
	Confirm       string
	ConfirmButton string
	Handle        func(ctx context.Context, items []T, input map[string]any) (any, error)
}

// DispatchRowAction routes POST /{resource}/{id}/actions/{action} to the
// registered typed handler.
func (r *Resource) DispatchRowAction(req *web.Request) *web.Response {
	name := req.PathValue("action")
	handler, ok := r.rowHandlers[name]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return handler(req)
}

// DispatchBulkAction routes POST /{resource}/bulk/{action} to the registered
// typed handler.
func (r *Resource) DispatchBulkAction(req *web.Request) *web.Response {
	name := req.PathValue("action")
	handler, ok := r.bulkHandlers[name]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return handler(req)
}

func makeRowActionHandler[T any](res *Resource, action RowAction[T]) web.Handler {
	return func(r *web.Request) *web.Response {
		if action.Handle == nil {
			return web.Abort(http.StatusInternalServerError)
		}
		if err := res.Authorize(r, action.Name); err != nil {
			return web.Abort(http.StatusForbidden)
		}
		item, err := model.FromRoute[T](r, res.PrimaryKey)
		if err != nil {
			return web.Fail(fmt.Errorf("panelkit action %s/%s find: %w", res.Name, action.Name, err))
		}
		input, err := requestInput(r)
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
		}
		result, err := action.Handle(r, &item, input)
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return actionResponse(result)
	}
}

func makeBulkActionHandler[T any](res *Resource, action BulkAction[T]) web.Handler {
	return func(r *web.Request) *web.Response {
		if action.Handle == nil {
			return web.Abort(http.StatusInternalServerError)
		}
		if err := res.Authorize(r, action.Name); err != nil {
			return web.Abort(http.StatusForbidden)
		}
		input, err := requestInput(r)
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
		}
		ids, err := bulkIDs(res, input)
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		if len(ids) == 0 {
			return web.JSON(map[string]string{"error": "ids must contain at least one identifier"}).
				WithStatus(http.StatusUnprocessableEntity)
		}
		items, err := model.Query[T]().WhereIn(res.PrimaryKey, ids).Get(r)
		if err != nil {
			return web.Fail(fmt.Errorf("panelkit bulk %s/%s load: %w", res.Name, action.Name, err))
		}
		if len(items) != len(ids) {
			return web.JSON(map[string]string{"error": "one or more selected records no longer exist"}).
				WithStatus(http.StatusNotFound)
		}
		result, err := action.Handle(r, items, input)
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return actionResponse(result)
	}
}

func actionResponse(result any) *web.Response {
	if result == nil {
		return web.JSON(map[string]bool{"ok": true})
	}
	return web.JSON(map[string]any{"ok": true, "result": result})
}

// bulkIDs normalises the "ids" JSON/form array into driver-friendly values,
// converting numeric identifiers to the resource primary key Go type.
func bulkIDs(res *Resource, input map[string]any) ([]any, error) {
	raw, ok := input["ids"]
	if !ok {
		return nil, fmt.Errorf("ids is required")
	}
	var parts []any
	switch value := raw.(type) {
	case []any:
		parts = value
	case []string:
		for _, item := range value {
			parts = append(parts, item)
		}
	case string:
		// Form-encoded repeated ids may arrive as a single comma list.
		for _, item := range splitCSV(value) {
			parts = append(parts, item)
		}
	default:
		return nil, fmt.Errorf("ids must be an array")
	}

	out := make([]any, 0, len(parts))
	for _, part := range parts {
		converted, err := convertValue(res.ModelType, res.PrimaryKey, part)
		if err != nil {
			return nil, fmt.Errorf("invalid id %v: %w", part, err)
		}
		if converted == nil {
			continue
		}
		out = append(out, converted)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("ids must contain at least one identifier")
	}
	return out, nil
}

func splitCSV(value string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(value); i++ {
		if i == len(value) || value[i] == ',' {
			item := value[start:i]
			for len(item) > 0 && (item[0] == ' ' || item[0] == '\t') {
				item = item[1:]
			}
			for len(item) > 0 && (item[len(item)-1] == ' ' || item[len(item)-1] == '\t') {
				item = item[:len(item)-1]
			}
			if item != "" {
				out = append(out, item)
			}
			start = i + 1
		}
	}
	return out
}

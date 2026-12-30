package panelkit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Authorize runs the resource policy for action. Resources without a policy
// are open; the host is expected to attach policies to sensitive resources.
func (r *Resource) Authorize(ctx context.Context, action string) error {
	if r.Policy == nil {
		return nil
	}
	return r.Policy(ctx, action, r)
}

func makeHandlers[T any](res *Resource) Handlers {
	return Handlers{
		Index: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "viewAny"); err != nil {
				return web.Abort(http.StatusForbidden)
			}

			query := model.Query[T]()
			if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" && len(res.SearchFields) > 0 {
				pattern := "%" + q + "%"
				query = query.WhereGroup(func(builder *model.Builder[T]) *model.Builder[T] {
					for i, column := range res.SearchFields {
						if i == 0 {
							builder = builder.WhereLike(column, pattern, false)
						} else {
							builder = builder.OrWhereLike(column, pattern, false)
						}
					}
					return builder
				})
			}

			rawCursor := strings.TrimSpace(r.URL.Query().Get("cursor"))
			rawPerPage := strings.TrimSpace(r.URL.Query().Get("per_page"))
			useCursor := rawCursor != "" || rawPerPage != "" || strings.TrimSpace(r.URL.Query().Get("paginate")) == "cursor"
			if !useCursor {
				items, err := query.Get(r)
				if err != nil {
					return web.Fail(fmt.Errorf("panelkit list %s: %w", res.Name, err))
				}
				return web.JSON(items)
			}

			perPage := defaultPerPage
			if rawPerPage != "" {
				n, err := strconv.Atoi(rawPerPage)
				if err != nil {
					return web.JSON(map[string]string{"error": "invalid per_page"}).WithStatus(http.StatusBadRequest)
				}
				perPage = normalizePerPage(n)
			}
			if rawCursor != "" {
				cursorID, err := DecodeCursor(rawCursor)
				if err != nil {
					return web.JSON(map[string]string{"error": "invalid cursor"}).WithStatus(http.StatusBadRequest)
				}
				query = query.WhereGt("id", cursorID)
			}
			query = query.OrderBy("id").Limit(perPage + 1)
			items, err := query.Get(r)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit list %s: %w", res.Name, err))
			}
			hasMore := len(items) > perPage
			if hasMore {
				items = items[:perPage]
			}
			nextCursor := ""
			if hasMore && len(items) > 0 {
				if id, ok := lastID(items[len(items)-1]); ok {
					nextCursor = EncodeCursor(id)
				}
			}
			return web.JSON(CursorPage[T]{Data: items, NextCursor: nextCursor, PerPage: perPage, HasMore: hasMore})
		},
		Show: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "view"); err != nil {
				return web.Abort(http.StatusForbidden)
			}
			item, err := model.FromRoute[T](r, res.PrimaryKey)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit find %s: %w", res.Name, err))
			}
			return web.JSON(item)
		},
		Create: func(r *web.Request) *web.Response {
			if res.ReadOnly {
				return web.Abort(http.StatusMethodNotAllowed)
			}
			if err := res.Authorize(r, "create"); err != nil {
				return web.Abort(http.StatusForbidden)
			}
			input, err := requestInput(r)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit read %s input: %w", res.Name, err))
			}
			value := reflect.New(res.ModelType)
			for _, column := range res.writable("create") {
				raw, ok := input[column]
				if !ok {
					continue
				}
				if err := setModelField(value.Elem(), column, raw); err != nil {
					return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
				}
			}
			item := value.Interface().(*T)
			if err := model.Create(r, item); err != nil {
				return web.Fail(fmt.Errorf("panelkit create %s: %w", res.Name, err))
			}
			return web.JSON(item).WithStatus(http.StatusCreated)
		},
		Update: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "update"); err != nil {
				return web.Abort(http.StatusForbidden)
			}
			item, err := model.FromRoute[T](r, res.PrimaryKey)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit find %s: %w", res.Name, err))
			}
			if res.ReadOnly {
				return web.Abort(http.StatusMethodNotAllowed)
			}
			input, err := requestInput(r)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit read %s input: %w", res.Name, err))
			}
			values := db.Values{}
			for _, column := range res.writable("update") {
				raw, ok := input[column]
				if !ok {
					continue
				}
				converted, err := convertValue(res.ModelType, column, raw)
				if err != nil {
					return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
				}
				values[column] = converted
			}
			if len(values) == 0 {
				return web.JSON(item)
			}
			if err := model.Update(r, &item, values); err != nil {
				return web.Fail(fmt.Errorf("panelkit update %s: %w", res.Name, err))
			}
			return web.JSON(item)
		},
		Destroy: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "delete"); err != nil {
				return web.Abort(http.StatusForbidden)
			}
			item, err := model.FromRoute[T](r, res.PrimaryKey)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit find %s: %w", res.Name, err))
			}
			if res.ReadOnly {
				return web.Abort(http.StatusMethodNotAllowed)
			}
			if err := model.Delete(r, &item); err != nil {
				return web.Fail(fmt.Errorf("panelkit delete %s: %w", res.Name, err))
			}
			return web.NoContent()
		},
	}
}

func lastID[T any](item T) (int64, bool) {
	v := reflect.ValueOf(item)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return 0, false
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if jsonName(sf) != "id" {
			continue
		}
		f := v.Field(i)
		switch f.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return f.Int(), true
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int64(f.Uint()), true
		}
	}
	return 0, false
}

func (r *Resource) writable(action string) []string {
	columns := r.AllowCreate
	if action == "update" {
		columns = r.AllowUpdate
	}
	if len(columns) > 0 {
		return columns
	}
	fields := r.Fields
	if len(fields) == 0 {
		fields = deriveFields(r.ModelType)
	}
	var out []string
	for _, field := range fields {
		if field.ReadOnly || field.Sensitive || field.Name == r.PrimaryKey {
			continue
		}
		out = append(out, field.Name)
	}
	return out
}

func requestInput(r *web.Request) (map[string]any, error) {
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var input map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&input); err != nil {
			return nil, fmt.Errorf("decode JSON body: %w", err)
		}
		return input, nil
	}
	if err := r.ParseForm(); err != nil {
		return nil, fmt.Errorf("parse form: %w", err)
	}
	input := map[string]any{}
	for key, values := range r.PostForm {
		if len(values) > 0 {
			input[key] = values[0]
		}
	}
	return input, nil
}

func findStructField(t reflect.Type, column string) (reflect.StructField, bool) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	for i := range t.NumField() {
		sf := t.Field(i)
		if jsonName(sf) == column {
			return sf, true
		}
	}
	return reflect.StructField{}, false
}

func setModelField(modelValue reflect.Value, column string, raw any) error {
	sf, ok := findStructField(modelValue.Type(), column)
	if !ok {
		return fmt.Errorf("unknown column %q", column)
	}
	target := modelValue.FieldByIndex(sf.Index)
	converted, err := convertToType(sf.Type, raw)
	if err != nil {
		return fmt.Errorf("column %s: %w", column, err)
	}
	if !converted.IsValid() {
		return nil
	}
	target.Set(converted)
	return nil
}

func convertValue(modelType reflect.Type, column string, raw any) (any, error) {
	sf, ok := findStructField(modelType, column)
	if !ok {
		return nil, fmt.Errorf("unknown column %q", column)
	}
	converted, err := convertToType(sf.Type, raw)
	if err != nil {
		return nil, fmt.Errorf("column %s: %w", column, err)
	}
	if !converted.IsValid() {
		return nil, nil
	}
	return converted.Interface(), nil
}

func convertToType(targetType reflect.Type, raw any) (reflect.Value, error) {
	nullable := targetType.Kind() == reflect.Pointer
	elemType := targetType
	if nullable {
		elemType = targetType.Elem()
	}
	if raw == nil {
		if nullable {
			return reflect.Zero(targetType), nil
		}
		return reflect.Zero(targetType), nil
	}
	if text, ok := raw.(string); ok && text == "" {
		if nullable {
			return reflect.Zero(targetType), nil
		}
		return reflect.Zero(targetType), nil
	}

	var base reflect.Value
	switch elemType.Kind() {
	case reflect.String:
		base = reflect.New(elemType).Elem()
		base.SetString(fmt.Sprint(raw))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value, err := parseInt64(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		base = reflect.New(elemType).Elem()
		base.SetInt(value)
	case reflect.Bool:
		value, err := parseBool(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		base = reflect.New(elemType).Elem()
		base.SetBool(value)
	case reflect.Struct:
		if elemType == reflect.TypeOf(time.Time{}) {
			parsed, err := parseTime(raw)
			if err != nil {
				return reflect.Value{}, err
			}
			base = reflect.ValueOf(parsed)
			if elemType != reflect.TypeOf(time.Time{}) {
				base = base.Convert(elemType)
			}
		} else {
			return reflect.Value{}, fmt.Errorf("unsupported struct type %s", elemType)
		}
	default:
		return reflect.Value{}, fmt.Errorf("unsupported type %s", elemType)
	}

	if nullable {
		ptr := reflect.New(elemType)
		ptr.Elem().Set(base)
		return ptr, nil
	}
	return base, nil
}

func parseInt64(raw any) (int64, error) {
	switch value := raw.(type) {
	case json.Number:
		return value.Int64()
	case float64:
		return int64(value), nil
	case int64:
		return value, nil
	case int:
		return int64(value), nil
	case string:
		return strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	default:
		return 0, fmt.Errorf("expected integer, got %T", raw)
	}
}

func parseBool(raw any) (bool, error) {
	switch value := raw.(type) {
	case bool:
		return value, nil
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			if value == "1" {
				return true, nil
			}
			if value == "0" {
				return false, nil
			}
			return false, fmt.Errorf("expected boolean")
		}
		return parsed, nil
	default:
		return false, fmt.Errorf("expected boolean, got %T", raw)
	}
}

func parseTime(raw any) (time.Time, error) {
	text := fmt.Sprint(raw)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("expected RFC3339 timestamp or date")
}

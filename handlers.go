package panelkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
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

// respondRecordError converts a record lookup / DB error into the manual JSON
// error envelope. Missing records become a consistent 404; other database
// errors go to web.Fail so their details never leak to the client.
func respondRecordError(err error) *web.Response {
	if db.IsNotFound(err) {
		return clientErrorResponse(http.StatusNotFound, "record not found")
	}
	return web.Fail(fmt.Errorf("panelkit db: %w", err))
}

func makeHandlers[T any](res *Resource) Handlers {
	return Handlers{
		Index: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "viewAny"); err != nil {
				return web.Abort(http.StatusForbidden)
			}

			listQuery, err := ParseListQuery(r.URL.Query(), res)
			if err != nil {
				return clientErrorResponse(http.StatusBadRequest, err.Error())
			}

			query := applySearch(model.Query[T](), res, listQuery.Search)

			query, err = applyFilters(query, res, listQuery.Filters)
			if err != nil {
				return clientErrorResponse(http.StatusBadRequest, err.Error())
			}
			query = applySoftDeleteScope(query, res)

			if !listQuery.CursorMode {
				query = applySort(query, listQuery.Sort, listQuery.SortDir)
				query = applyListRowLimit(query, res)
				items, err := query.Get(r)
				if err != nil {
					return web.Fail(fmt.Errorf("panelkit list %s: %w", res.Name, err))
				}
				return web.JSON(items)
			}

			// Cursor pagination is keyset-based and walks the primary key, so
			// custom sort is intentionally ignored in this mode.
			if listQuery.Cursor != "" {
				key, err := res.cursorKeyValue(listQuery.Cursor)
				if err != nil {
					return clientErrorResponse(http.StatusBadRequest, "invalid cursor")
				}
				query = query.WhereGt(res.PrimaryKey, key)
			}
			perPage := listQuery.PerPage
			query = query.OrderBy(res.PrimaryKey).Limit(perPage + 1)
			items, err := query.Get(r)
			if err != nil {
				return web.Fail(fmt.Errorf("panelkit list %s: %w", res.Name, err))
			}
			hasMore := len(items) > perPage
			nextCursor := ""
			if hasMore && len(items) > 0 {
				items = items[:perPage]
				if key, ok := res.rowKeyValue(items[len(items)-1]); ok {
					nextCursor = encodeCursorValue(key)
				}
			}
			// Jika cursor tidak bisa diencode, jangan klaim ada halaman berikutnya
			// dengan next_cursor kosong. Clients yang mengandalkan cursor untuk
			// paginasi akan berhenti dengan aman.
			if nextCursor == "" {
				hasMore = false
			}
			return web.JSON(CursorPage[T]{Data: items, NextCursor: nextCursor, PerPage: perPage, HasMore: hasMore})
		},
		Show: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "view"); err != nil {
				return web.Abort(http.StatusForbidden)
			}
			item, err := findRecord[T](res, r)
			if err != nil {
				return respondRecordError(err)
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
				return clientErrorResponse(http.StatusBadRequest, err.Error())
			}
			if fieldErrs := validateWrite(res, "create", input); len(fieldErrs) > 0 {
				return validationErrorResponse(fieldErrs)
			}
			value := reflect.New(res.ModelType)
			for _, column := range res.writable("create") {
				raw, ok := input[column]
				if !ok {
					continue
				}
				if err := setModelField(value.Elem(), column, raw); err != nil {
					return validationErrorResponse(map[string]string{column: err.Error()})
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
			item, err := findRecord[T](res, r)
			if err != nil {
				return respondRecordError(err)
			}
			if res.ReadOnly {
				return web.Abort(http.StatusMethodNotAllowed)
			}
			input, err := requestInput(r)
			if err != nil {
				return clientErrorResponse(http.StatusBadRequest, err.Error())
			}
			if fieldErrs := validateWrite(res, "update", input); len(fieldErrs) > 0 {
				return validationErrorResponse(fieldErrs)
			}
			values := db.Values{}
			for _, column := range res.writable("update") {
				raw, ok := input[column]
				if !ok {
					continue
				}
				converted, err := convertValue(res.ModelType, column, raw)
				if err != nil {
					return validationErrorResponse(map[string]string{column: err.Error()})
				}
				values[column] = converted
			}
			if len(values) == 0 {
				return web.JSON(item)
			}
			if err := model.Update(r, &item, values); err != nil {
				return respondRecordError(err)
			}
			return web.JSON(item)
		},
		Destroy: func(r *web.Request) *web.Response {
			if err := res.Authorize(r, "delete"); err != nil {
				return web.Abort(http.StatusForbidden)
			}
			item, err := findRecord[T](res, r)
			if err != nil {
				return respondRecordError(err)
			}
			if res.ReadOnly {
				return web.Abort(http.StatusMethodNotAllowed)
			}
			if res.SoftDelete {
				if err := model.Update(r, &item, softDeleteValues(res, date.Now(r))); err != nil {
					return respondRecordError(err)
				}
				return web.NoContent()
			}
			if err := model.Delete(r, &item); err != nil {
				return respondRecordError(err)
			}
			return web.NoContent()
		},
	}
}

// findRecord loads the row named by the route's {id} parameter, matching the
// resource's declared primary key column rather than assuming it is named
// "id". Unparseable or empty ids map to the same 404 as a missing row.
func findRecord[T any](res *Resource, r *web.Request) (T, error) {
	var zero T
	query, err := recordByRouteID[T](res, r.PathValue("id"))
	if err != nil {
		return zero, err
	}
	return query.First(r)
}

func recordByRouteID[T any](res *Resource, rawID string) (*model.Builder[T], error) {
	if rawID == "" {
		return nil, &db.NotFoundError{Table: res.Table}
	}
	key, err := convertValue(res.ModelType, res.PrimaryKey, rawID)
	if err != nil || key == nil {
		return nil, &db.NotFoundError{Table: res.Table}
	}
	query := model.Query[T]().WhereEq(res.PrimaryKey, key)
	return applySoftDeleteScope(query, res), nil
}

// applySearch applies literal substring search (case-insensitive) across the
// resource search fields. Values are always bound as parameters and LIKE
// wildcards are escaped, so user input cannot widen the match.
func applySearch[T any](query *model.Builder[T], res *Resource, term string) *model.Builder[T] {
	if term == "" || len(res.SearchFields) == 0 {
		return query
	}
	columns := make([]string, 0, len(res.SearchFields))
	for _, column := range res.SearchFields {
		if fieldNamePattern.MatchString(column) {
			columns = append(columns, column)
		}
	}
	if len(columns) == 0 {
		return query
	}
	if len(columns) == 1 {
		// WhereContains uses the framework's own ESCAPE clause from v0.7.0.
		return query.WhereContains(columns[0], term)
	}

	// v0.7.0 exposes WhereContains only as an AND clause, so an OR search uses
	// the same "lower(col) like lower(?) escape ?" expression with bound
	// parameters. Column names are validated snake_case resource fields, never
	// request input.
	pattern := "%" + escapeLikeLiteral(term) + "%"
	return query.WhereGroup(func(builder *model.Builder[T]) *model.Builder[T] {
		for i, column := range columns {
			clause := "lower(" + column + ") like lower(?) escape ?"
			if i == 0 {
				builder = builder.WhereRaw(clause, pattern, `\`)
			} else {
				builder = builder.OrWhereRaw(clause, pattern, `\`)
			}
		}
		return builder
	})
}

var likeLiteralEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLikeLiteral(text string) string {
	return likeLiteralEscaper.Replace(text)
}

// applyListRowLimit applies the explicit MaxListRows cap to non-cursor list
// responses. Positive caps intentionally truncate the array to the first n
// rows; cursor mode has its own per_page limit and is not capped here.
func applyListRowLimit[T any](query *model.Builder[T], res *Resource) *model.Builder[T] {
	if res.MaxListRows > 0 {
		return query.Limit(res.MaxListRows)
	}
	return query
}

func (r *Resource) writable(action string) []string {
	columns := r.AllowCreate
	if action == "update" {
		columns = r.AllowUpdate
	}
	fields := r.Fields
	if len(fields) == 0 && r.ModelType != nil {
		fields = deriveFields(r.ModelType)
	}

	// ReadOnly, Sensitive and the primary key can never be written through
	// CRUD, even when an explicit allowlist names them. The allowlist decides
	// which ordinary columns are accepted; it never overrides field safety.
	blocked := map[string]bool{}
	if r.PrimaryKey != "" {
		blocked[r.PrimaryKey] = true
	}
	if r.SoftDelete {
		blocked[r.softDeleteColumn()] = true
	}
	for _, field := range fields {
		if field.ReadOnly || field.Sensitive {
			blocked[field.Name] = true
		}
	}

	filter := func(in []string) []string {
		out := make([]string, 0, len(in))
		for _, column := range in {
			if blocked[column] {
				continue
			}
			out = append(out, column)
		}
		return out
	}

	if len(columns) > 0 {
		return filter(columns)
	}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if blocked[field.Name] {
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
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value, err := parseUint64(raw, elemType)
		if err != nil {
			return reflect.Value{}, err
		}
		base = reflect.New(elemType).Elem()
		base.SetUint(value)
	case reflect.Float32, reflect.Float64:
		value, err := parseFloat64(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		base = reflect.New(elemType).Elem()
		base.SetFloat(value)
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

func parseUint64(raw any, target reflect.Type) (uint64, error) {
	max := ^uint64(0)
	if bits := target.Bits(); bits < 64 {
		max = (uint64(1) << bits) - 1
	}
	overflowErr := func() error {
		return fmt.Errorf("value %v overflows %s (max %d)", raw, target, max)
	}
	convert := func(value uint64) (uint64, error) {
		if value > max {
			return 0, overflowErr()
		}
		return value, nil
	}
	parseText := func(text string) (uint64, error) {
		text = strings.TrimSpace(text)
		if text == "" {
			return 0, fmt.Errorf("expected %s", target)
		}
		if strings.HasPrefix(text, "-") {
			return 0, fmt.Errorf("value %s is negative; expected %s", text, target)
		}
		value, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return 0, overflowErr()
			}
			return 0, fmt.Errorf("expected %s, got %q", target, text)
		}
		return convert(value)
	}

	switch value := raw.(type) {
	case json.Number:
		return parseText(value.String())
	case string:
		return parseText(value)
	case float64:
		return parseUintFromFloat(value, target, max)
	case float32:
		return parseUintFromFloat(float64(value), target, max)
	case int:
		if value < 0 {
			return 0, fmt.Errorf("value %d is negative; expected %s", value, target)
		}
		return convert(uint64(value))
	case int8:
		if value < 0 {
			return 0, fmt.Errorf("value %d is negative; expected %s", value, target)
		}
		return convert(uint64(value))
	case int16:
		if value < 0 {
			return 0, fmt.Errorf("value %d is negative; expected %s", value, target)
		}
		return convert(uint64(value))
	case int32:
		if value < 0 {
			return 0, fmt.Errorf("value %d is negative; expected %s", value, target)
		}
		return convert(uint64(value))
	case int64:
		if value < 0 {
			return 0, fmt.Errorf("value %d is negative; expected %s", value, target)
		}
		return convert(uint64(value))
	case uint:
		return convert(uint64(value))
	case uint8:
		return convert(uint64(value))
	case uint16:
		return convert(uint64(value))
	case uint32:
		return convert(uint64(value))
	case uint64:
		return convert(value)
	default:
		return 0, fmt.Errorf("expected %s, got %T", target, raw)
	}
}

func parseUintFromFloat(value float64, target reflect.Type, max uint64) (uint64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("expected %s, got %v", target, value)
	}
	if value < 0 {
		return 0, fmt.Errorf("value %v is negative; expected %s", value, target)
	}
	if math.Trunc(value) != value {
		return 0, fmt.Errorf("value %v is not a whole number; expected %s", value, target)
	}
	if target.Bits() == 64 {
		if value >= math.Ldexp(1, 64) {
			return 0, fmt.Errorf("value %v overflows %s (max %d)", value, target, max)
		}
	} else if value > float64(max) {
		return 0, fmt.Errorf("value %v overflows %s (max %d)", value, target, max)
	}
	return uint64(value), nil
}

func parseFloat64(raw any) (float64, error) {
	switch value := raw.(type) {
	case json.Number:
		return value.Float64()
	case float64:
		return value, nil
	case float32:
		return float64(value), nil
	case int64:
		return float64(value), nil
	case int:
		return float64(value), nil
	case string:
		return strconv.ParseFloat(strings.TrimSpace(value), 64)
	default:
		return 0, fmt.Errorf("expected number, got %T", raw)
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

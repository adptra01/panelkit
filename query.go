package panelkit

import (
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Filter operators accepted by the list endpoint.
const (
	OpEq      = "eq"
	OpNe      = "ne"
	OpGt      = "gt"
	OpGe      = "ge"
	OpLt      = "lt"
	OpLe      = "le"
	OpLike    = "like"
	OpIn      = "in"
	OpNull    = "null"
	OpNotNull = "not_null"
)

var (
	filterKeyPattern = regexp.MustCompile(`^filter\[([a-z][a-z0-9_]*)\](?:\[([a-z_]+)\])?$`)
	sortKeyPattern   = regexp.MustCompile(`^-?[a-z][a-z0-9_]*$`)
)

// FilterValue is one validated list filter.
type FilterValue struct {
	Field  string
	Op     string
	Value  string
	Values []string
}

// ListQuery is the parsed and allowlist-validated list request.
type ListQuery struct {
	Search     string
	Sort       string
	SortDir    string
	Filters    []FilterValue
	Cursor     string
	PerPage    int
	PerPageSet bool
	CursorMode bool
}

// ParseListQuery decodes q, sort/direction and filter[field][op] parameters and
// validates every column against the resource declaration. It never touches
// the database, so it can be unit tested and reused by custom handlers.
func ParseListQuery(values url.Values, res *Resource) (ListQuery, error) {
	q := ListQuery{
		Search:  strings.TrimSpace(values.Get("q")),
		SortDir: "asc",
		PerPage: defaultPerPage,
	}

	if raw := strings.TrimSpace(values.Get("per_page")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return q, fmt.Errorf("invalid per_page %q: must be an integer", raw)
		}
		q.PerPageSet = true
		q.PerPage = normalizePerPage(n)
	}

	q.Cursor = strings.TrimSpace(values.Get("cursor"))
	paginate := strings.TrimSpace(values.Get("paginate"))
	q.CursorMode = q.Cursor != "" || q.PerPageSet || paginate == "cursor"

	if rawSort := strings.TrimSpace(values.Get("sort")); rawSort != "" {
		if !sortKeyPattern.MatchString(rawSort) {
			return q, fmt.Errorf("invalid sort parameter %q", rawSort)
		}
		sort := strings.TrimPrefix(rawSort, "-")
		dir := strings.ToLower(strings.TrimSpace(values.Get("direction")))
		if strings.HasPrefix(rawSort, "-") {
			dir = "desc"
		}
		if dir == "" {
			dir = "asc"
		}
		if dir != "asc" && dir != "desc" {
			return q, fmt.Errorf("invalid direction %q: use asc or desc", dir)
		}
		if err := res.ensureQueryField(sort); err != nil {
			return q, err
		}
		q.Sort = sort
		q.SortDir = dir
	}

	allowed := res.filterAllowlist()
	for key, vals := range values {
		match := filterKeyPattern.FindStringSubmatch(key)
		if match == nil {
			continue
		}
		field, op := match[1], normalizeOperator(match[2])
		if op == "" {
			op = OpEq
		}
		filter, ok := allowed[field]
		if !ok {
			return q, fmt.Errorf("filter field %q is not allowed", field)
		}
		if !filter.opAllowed(op) {
			return q, fmt.Errorf("operator %q is not allowed for filter %q", op, field)
		}
		if len(vals) == 0 {
			continue
		}
		raw := vals[0]
		fv := FilterValue{Field: filter.effectiveField(field), Op: op, Value: raw}
		switch op {
		case OpIn:
			parts := strings.Split(raw, ",")
			fv.Values = make([]string, 0, len(parts))
			for _, part := range parts {
				if part = strings.TrimSpace(part); part != "" {
					fv.Values = append(fv.Values, part)
				}
			}
			if len(fv.Values) == 0 {
				return q, fmt.Errorf("filter %q with operator in requires at least one value", field)
			}
		case OpNull, OpNotNull:
			// No value required.
		default:
			if strings.TrimSpace(raw) == "" {
				return q, fmt.Errorf("filter %q requires a value", field)
			}
		}
		q.Filters = append(q.Filters, fv)
	}

	return q, nil
}

type filterAllow struct {
	field string
	ops   map[string]bool
}

func (f filterAllow) effectiveField(fallback string) string {
	if f.field != "" {
		return f.field
	}
	return fallback
}

func (f filterAllow) opAllowed(op string) bool {
	if len(f.ops) == 0 {
		return true
	}
	return f.ops[op]
}

// filterAllowlist resolves the columns/operators a client may filter. When the
// resource declares explicit Filters those win; otherwise every non-sensitive
// declared field is filterable with the default operator set for its type.
func (r *Resource) filterAllowlist() map[string]filterAllow {
	out := map[string]filterAllow{}
	if len(r.Filters) > 0 {
		for _, f := range r.Filters {
			field := f.Field
			if field == "" {
				field = f.Name
			}
			ops := map[string]bool{}
			for _, op := range f.Operators {
				ops[op] = true
			}
			out[f.Name] = filterAllow{field: field, ops: ops}
		}
		return out
	}
	for _, f := range r.Fields {
		if f.Sensitive {
			continue
		}
		out[f.Name] = filterAllow{ops: defaultOperators(f.Type)}
	}
	return out
}

// normalizeOperator accepts common query-language aliases (gte/lte/neq) in
// addition to the canonical short operators.
func normalizeOperator(op string) string {
	switch op {
	case "":
		return ""
	case "gte":
		return OpGe
	case "lte":
		return OpLe
	case "neq":
		return OpNe
	case "contains":
		return OpLike
	case "isnull":
		return OpNull
	case "notnull":
		return OpNotNull
	default:
		return op
	}
}

func defaultOperators(fieldType string) map[string]bool {
	switch fieldType {
	case "bool":
		return map[string]bool{OpEq: true, OpNe: true, OpNull: true, OpNotNull: true}
	case "int", "float":
		return map[string]bool{
			OpEq: true, OpNe: true, OpGt: true, OpGe: true,
			OpLt: true, OpLe: true, OpIn: true, OpNull: true, OpNotNull: true,
		}
	case "datetime":
		return map[string]bool{
			OpEq: true, OpGt: true, OpGe: true, OpLt: true, OpLe: true,
			OpNull: true, OpNotNull: true,
		}
	default:
		return map[string]bool{
			OpEq: true, OpNe: true, OpLike: true, OpIn: true,
			OpNull: true, OpNotNull: true,
		}
	}
}

func (r *Resource) ensureQueryField(name string) error {
	for _, f := range r.Fields {
		if f.Name == name {
			if f.Sensitive {
				return fmt.Errorf("sort field %q is not allowed", name)
			}
			return nil
		}
	}
	// Fields skipped by derivation (timestamps) are still valid sort columns
	// when they exist on the model.
	if r.ModelType != nil && r.ModelType.Kind() == reflect.Struct {
		if _, found := modelFieldByJSON(r.ModelType, name); found {
			return nil
		}
	}
	return fmt.Errorf("sort field %q is not declared on resource %q", name, r.Name)
}

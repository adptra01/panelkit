package panelkit

import (
	"fmt"

	"go.laravel.com/model"
)

// applyFilters translates validated FilterValues into query builder clauses.
// Values are converted to the resource field's Go type so PostgreSQL receives
// the correct parameter type.
func applyFilters[T any](query *model.Builder[T], res *Resource, filters []FilterValue) (*model.Builder[T], error) {
	for _, filter := range filters {
		column := filter.Field
		switch filter.Op {
		case OpLike:
			// WhereContains treats % and _ literally and binds an ESCAPE
			// clause, so user input cannot act as a wildcard.
			query = query.WhereContains(column, filter.Value)
		case OpNull:
			query = query.WhereNull(column)
		case OpNotNull:
			query = query.WhereNotNull(column)
		case OpIn:
			values := make([]any, 0, len(filter.Values))
			for _, raw := range filter.Values {
				converted, err := convertValue(res.ModelType, column, raw)
				if err != nil {
					return query, fmt.Errorf("filter %s: %w", column, err)
				}
				values = append(values, converted)
			}
			query = query.WhereIn(column, values)
		default:
			value, err := convertValue(res.ModelType, column, filter.Value)
			if err != nil {
				return query, fmt.Errorf("filter %s: %w", column, err)
			}
			switch filter.Op {
			case OpEq:
				query = query.WhereEq(column, value)
			case OpNe:
				query = query.WhereNe(column, value)
			case OpGt:
				query = query.WhereGt(column, value)
			case OpGe:
				query = query.WhereGe(column, value)
			case OpLt:
				query = query.WhereLt(column, value)
			case OpLe:
				query = query.WhereLe(column, value)
			default:
				return query, fmt.Errorf("unsupported operator %q", filter.Op)
			}
		}
	}
	return query, nil
}

// applySort applies a validated sort specification.
func applySort[T any](query *model.Builder[T], sort, direction string) *model.Builder[T] {
	if sort == "" {
		return query
	}
	if direction == "desc" {
		return query.OrderByDesc(sort)
	}
	return query.OrderBy(sort)
}

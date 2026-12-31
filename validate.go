package panelkit

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/web"
)

// clientErrorResponse renders a consistent client-error JSON envelope. Both
// "message" and the legacy "error" key carry the same text so existing clients
// keep working; validation failures may add a field -> message map under
// "errors".
func clientErrorResponse(status int, message string, fields ...map[string]string) *web.Response {
	payload := map[string]any{
		"message": message,
		"error":   message,
	}
	for _, fieldErrs := range fields {
		if fieldErrs != nil {
			payload["errors"] = fieldErrs
			break
		}
	}
	return web.JSON(payload).WithStatus(status)
}

func validationErrorResponse(fieldErrs map[string]string) *web.Response {
	first := "validation failed"
	keys := make([]string, 0, len(fieldErrs))
	for key := range fieldErrs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) > 0 {
		first = fieldErrs[keys[0]]
	}
	return clientErrorResponse(http.StatusUnprocessableEntity, first, fieldErrs)
}

// validateWrite checks required fields and declarative constraints. It returns
// a field -> message map; an empty map means the input is acceptable. Type
// conversion is enforced separately by the model mapping layer.
func validateWrite(res *Resource, action string, input map[string]any) map[string]string {
	errs := map[string]string{}

	form := make(map[string]FormField, len(res.FormFields))
	for _, field := range res.FormFields {
		form[field.Name] = field
	}

	writable := map[string]bool{}
	for _, column := range res.writable(action) {
		writable[column] = true
	}

	if action == "create" {
		required := map[string]bool{}
		for _, column := range res.RequiredCols {
			required[column] = true
		}
		for _, field := range res.FormFields {
			if field.Required {
				required[field.Name] = true
			}
		}
		for column := range required {
			if !writable[column] {
				continue
			}
			if raw, present := input[column]; !present || isEmptyValue(raw) {
				errs[column] = "this field is required"
			}
		}
	}

	for name, raw := range input {
		field, ok := form[name]
		if !ok || isEmptyValue(raw) {
			continue
		}
		if message := checkFieldConstraints(field, raw); message != "" {
			errs[name] = message
		}
	}

	return errs
}

func checkFieldConstraints(field FormField, raw any) string {
	text, isString := raw.(string)

	if len(field.Options) > 0 {
		value := fmt.Sprint(raw)
		allowed := false
		for _, option := range field.Options {
			if option.Value == value {
				allowed = true
				break
			}
		}
		if !allowed {
			return "value is not one of the allowed options"
		}
	}

	if field.Pattern != "" && isString {
		matched, err := regexp.MatchString(field.Pattern, text)
		if err == nil && !matched {
			if field.PatternError != "" {
				return field.PatternError
			}
			return "value does not match the required format"
		}
	}

	if field.MinLength != nil && isString && len([]rune(text)) < *field.MinLength {
		return fmt.Sprintf("must be at least %d characters", *field.MinLength)
	}
	if field.MaxLength != nil && isString && len([]rune(text)) > *field.MaxLength {
		return fmt.Sprintf("must be at most %d characters", *field.MaxLength)
	}

	if field.Min != nil || field.Max != nil {
		if number, ok := asFloat(raw); ok {
			if field.Min != nil && number < *field.Min {
				return fmt.Sprintf("must be at least %s", formatFloat(*field.Min))
			}
			if field.Max != nil && number > *field.Max {
				return fmt.Sprintf("must be at most %s", formatFloat(*field.Max))
			}
		}
	}

	return ""
}

func asFloat(raw any) (float64, bool) {
	switch value := raw.(type) {
	case float64:
		return value, true
	case float32:
		return float64(value), true
	case int:
		return float64(value), true
	case int64:
		return float64(value), true
	case jsonNumber:
		n, err := value.Float64()
		return n, err == nil
	case string:
		n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		return n, err == nil
	default:
		return 0, false
	}
}

// jsonNumber is satisfied by encoding/json.Number without importing it here.
type jsonNumber interface {
	Float64() (float64, error)
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func isEmptyValue(raw any) bool {
	switch value := raw.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(value) == ""
	case []any:
		return len(value) == 0
	case []string:
		return len(value) == 0
	case map[string]any:
		return len(value) == 0
	default:
		return false
	}
}

// validateSchemaDeclarations checks schema references and action names at
// startup so mistakes fail fast instead of producing broken clients.
func (r *Resource) validateSchemaDeclarations(names map[string]Field) error {
	for _, column := range r.Columns {
		if !fieldNamePattern.MatchString(column.Name) {
			return fmt.Errorf("panelkit: resource %s: column %q must be snake_case", r.Name, column.Name)
		}
		if !r.knownField(column.Name, names) {
			return fmt.Errorf("panelkit: resource %s: column %q is not declared", r.Name, column.Name)
		}
	}
	for _, field := range r.FormFields {
		if !fieldNamePattern.MatchString(field.Name) {
			return fmt.Errorf("panelkit: resource %s: form field %q must be snake_case", r.Name, field.Name)
		}
		if _, ok := names[field.Name]; !ok {
			return fmt.Errorf("panelkit: resource %s: form field %q is not declared", r.Name, field.Name)
		}
		if field.Pattern != "" {
			if _, err := regexp.Compile(field.Pattern); err != nil {
				return fmt.Errorf("panelkit: resource %s: form field %q has invalid pattern: %w", r.Name, field.Name, err)
			}
		}
	}
	for _, filter := range r.Filters {
		if !fieldNamePattern.MatchString(filter.Name) {
			return fmt.Errorf("panelkit: resource %s: filter %q must be snake_case", r.Name, filter.Name)
		}
		target := filter.Field
		if target == "" {
			target = filter.Name
		}
		if !r.knownField(target, names) {
			return fmt.Errorf("panelkit: resource %s: filter %q references undeclared field %q", r.Name, filter.Name, target)
		}
		for _, op := range filter.Operators {
			if !knownOperator(op) {
				return fmt.Errorf("panelkit: resource %s: filter %q uses unknown operator %q", r.Name, filter.Name, op)
			}
		}
	}
	if err := validateActionDefs(r.Name, "row action", r.RowActions); err != nil {
		return err
	}
	if err := validateActionDefs(r.Name, "bulk action", r.BulkActions); err != nil {
		return err
	}
	return nil
}

func validateActionDefs(resource, kind string, actions []ActionDef) error {
	seen := map[string]bool{}
	for _, action := range actions {
		if !fieldNamePattern.MatchString(action.Name) {
			return fmt.Errorf("panelkit: resource %s: %s name %q must be snake_case", resource, kind, action.Name)
		}
		if seen[action.Name] {
			return fmt.Errorf("panelkit: resource %s: duplicate %s %q", resource, kind, action.Name)
		}
		seen[action.Name] = true
	}
	return nil
}

// knownField reports whether name is an exposed resource field or a real
// model field. Timestamps such as created_at are intentionally skipped by
// deriveFields but still present in JSON rows, so columns/filters may target
// them.
func (r *Resource) knownField(name string, names map[string]Field) bool {
	if _, ok := names[name]; ok {
		return true
	}
	if r.ModelType != nil && r.ModelType.Kind() == reflect.Struct {
		_, found := modelFieldByJSON(r.ModelType, name)
		return found
	}
	return false
}

func knownOperator(op string) bool {
	switch op {
	case OpEq, OpNe, OpGt, OpGe, OpLt, OpLe, OpLike, OpIn, OpNull, OpNotNull:
		return true
	default:
		return false
	}
}

package panelkit

import (
	"strings"
	"unicode"
)

// Form component names understood by schema-driven clients.
const (
	ComponentText     = "text"
	ComponentTextarea = "textarea"
	ComponentNumber   = "number"
	ComponentCheckbox = "checkbox"
	ComponentSelect   = "select"
	ComponentDate     = "date"
	ComponentDateTime = "datetime"
	ComponentHidden   = "hidden"
)

// Column display kinds.
const (
	ColumnText     = "text"
	ColumnNumber   = "number"
	ColumnBool     = "bool"
	ColumnDateTime = "datetime"
	ColumnBadge    = "badge"
)

// Filter kinds.
const (
	FilterText    = "text"
	FilterSelect  = "select"
	FilterBoolean = "boolean"
	FilterDate    = "date"
	FilterNumber  = "number"
)

// Option is one select/radio option.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Column describes one table column in the schema contract.
type Column struct {
	Name       string            `json:"name"`
	Label      string            `json:"label,omitempty"`
	Type       string            `json:"type,omitempty"`
	Sortable   bool              `json:"sortable,omitempty"`
	Searchable bool              `json:"searchable,omitempty"`
	Toggleable bool              `json:"toggleable,omitempty"`
	Hidden     bool              `json:"hidden,omitempty"`
	ReadOnly   bool              `json:"read_only,omitempty"`
	Align      string            `json:"align,omitempty"`
	Prefix     string            `json:"prefix,omitempty"`
	Suffix     string            `json:"suffix,omitempty"`
	Options    map[string]string `json:"options,omitempty"`
	Colors     map[string]string `json:"colors,omitempty"`
}

// FormField describes one form control and its validation hints.
type FormField struct {
	Name         string   `json:"name"`
	Label        string   `json:"label,omitempty"`
	Component    string   `json:"component"`
	Type         string   `json:"type,omitempty"`
	Placeholder  string   `json:"placeholder,omitempty"`
	Help         string   `json:"help,omitempty"`
	Required     bool     `json:"required,omitempty"`
	Disabled     bool     `json:"disabled,omitempty"`
	ReadOnly     bool     `json:"read_only,omitempty"`
	Options      []Option `json:"options,omitempty"`
	Min          *float64 `json:"min,omitempty"`
	Max          *float64 `json:"max,omitempty"`
	MinLength    *int     `json:"min_length,omitempty"`
	MaxLength    *int     `json:"max_length,omitempty"`
	Pattern      string   `json:"pattern,omitempty"`
	PatternError string   `json:"pattern_error,omitempty"`
	ColSpan      int      `json:"col_span,omitempty"`
	Rows         int      `json:"rows,omitempty"`
	Default      any      `json:"default,omitempty"`
}

// Filter describes one table filter control.
type Filter struct {
	Name      string   `json:"name"`
	Label     string   `json:"label,omitempty"`
	Field     string   `json:"field,omitempty"`
	Kind      string   `json:"kind"`
	Operators []string `json:"operators,omitempty"`
	Options   []Option `json:"options,omitempty"`
}

// ActionDef is the serializable description of a row or bulk action. The
// executable handler stays on the Resource and is never serialized.
type ActionDef struct {
	Name          string `json:"name"`
	Label         string `json:"label"`
	Icon          string `json:"icon,omitempty"`
	Color         string `json:"color,omitempty"`
	Confirm       string `json:"confirm,omitempty"`
	ConfirmButton string `json:"confirm_button,omitempty"`
	Bulk          bool   `json:"bulk,omitempty"`
}

// NavItem is one resource link in panel navigation.
type NavItem struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"`
	Group string `json:"group,omitempty"`
	Sort  int    `json:"sort,omitempty"`
	URL   string `json:"url"`
}

// NavGroup groups navigation items under a label.
type NavGroup struct {
	Label string    `json:"label"`
	Items []NavItem `json:"items"`
}

// Endpoints lists the HTTP routes a schema-driven client uses.
type Endpoints struct {
	List   string `json:"list"`
	Create string `json:"create"`
	Show   string `json:"show"`
	Update string `json:"update"`
	Delete string `json:"delete"`
	Meta   string `json:"meta"`
}

// ResourceSchema is the full schema contract for one resource.
type ResourceSchema struct {
	Name         string          `json:"name"`
	Label        string          `json:"label"`
	PluralLabel  string          `json:"plural_label"`
	Group        string          `json:"group,omitempty"`
	Icon         string          `json:"icon,omitempty"`
	Sort         int             `json:"sort,omitempty"`
	PrimaryKey   string          `json:"primary_key"`
	ReadOnly     bool            `json:"read_only"`
	Searchable   []string        `json:"searchable,omitempty"`
	Capabilities map[string]bool `json:"capabilities"`
	Endpoints    Endpoints       `json:"endpoints"`
	Columns      []Column        `json:"columns"`
	Form         []FormField     `json:"form"`
	Filters      []Filter        `json:"filters,omitempty"`
	RowActions   []ActionDef     `json:"row_actions,omitempty"`
	BulkActions  []ActionDef     `json:"bulk_actions,omitempty"`
	Relations    []Relation      `json:"relations,omitempty"`
}

// PanelSchema is the top-level metadata document served at /meta.
type PanelSchema struct {
	Name       string           `json:"name"`
	Prefix     string           `json:"prefix"`
	Resources  []ResourceSchema `json:"resources"`
	Navigation []NavGroup       `json:"navigation"`
}

func (r *Resource) schema(prefix string) ResourceSchema {
	label := r.Label
	if label == "" {
		label = Humanize(r.Name)
	}
	plural := r.PluralLabel
	if plural == "" {
		plural = Pluralize(label)
	}
	base := prefix + "/" + r.Name

	caps := map[string]bool{
		"create":      !r.ReadOnly,
		"update":      !r.ReadOnly,
		"delete":      !r.ReadOnly,
		"search":      len(r.SearchFields) > 0,
		"cursor":      true,
		"filters":     true,
		"sort":        true,
		"actions":     len(r.RowActions)+len(r.BulkActions) > 0,
		"soft_delete": r.SoftDelete,
	}

	return ResourceSchema{
		Name:         r.Name,
		Label:        label,
		PluralLabel:  plural,
		Group:        r.Group,
		Icon:         r.Icon,
		Sort:         r.NavSort,
		PrimaryKey:   r.PrimaryKey,
		ReadOnly:     r.ReadOnly,
		Searchable:   append([]string(nil), r.SearchFields...),
		Capabilities: caps,
		Endpoints: Endpoints{
			List:   base,
			Create: base,
			Show:   base + "/{id}",
			Update: base + "/{id}",
			Delete: base + "/{id}",
			Meta:   prefix + "/meta/" + r.Name,
		},
		Columns:     r.schemaColumns(),
		Form:        r.schemaForm(),
		Filters:     append([]Filter(nil), r.Filters...),
		RowActions:  append([]ActionDef(nil), r.RowActions...),
		BulkActions: append([]ActionDef(nil), r.BulkActions...),
		Relations:   append([]Relation(nil), r.Relations...),
	}
}

func (r *Resource) schemaColumns() []Column {
	if len(r.Columns) > 0 {
		out := make([]Column, len(r.Columns))
		copy(out, r.Columns)
		for i := range out {
			if out[i].Label == "" {
				out[i].Label = Humanize(out[i].Name)
			}
			if out[i].Type == "" {
				out[i].Type = ColumnText
			}
		}
		return out
	}
	out := make([]Column, 0, len(r.Fields))
	for _, f := range r.Fields {
		if f.Sensitive {
			continue
		}
		kind := ColumnText
		switch f.Type {
		case "int":
			kind = ColumnNumber
		case "bool":
			kind = ColumnBool
		case "datetime":
			kind = ColumnDateTime
		}
		out = append(out, Column{
			Name:     f.Name,
			Label:    Humanize(f.Name),
			Type:     kind,
			Sortable: true,
			ReadOnly: f.ReadOnly || r.isSoftDeleteColumn(f.Name),
		})
	}
	return out
}

func (r *Resource) schemaForm() []FormField {
	if r.formExplicit && len(r.FormFields) > 0 {
		out := make([]FormField, len(r.FormFields))
		copy(out, r.FormFields)
		for i := range out {
			if out[i].Label == "" {
				out[i].Label = Humanize(out[i].Name)
			}
			if out[i].Component == "" {
				out[i].Component = componentForType(out[i].Type)
			}
		}
		return out
	}

	writable := r.writable("create")
	out := make([]FormField, 0, len(writable))
	byName := map[string]Field{}
	for _, f := range r.Fields {
		byName[f.Name] = f
	}
	for _, name := range writable {
		f := byName[name]
		out = append(out, FormField{
			Name:      name,
			Label:     Humanize(name),
			Type:      f.Type,
			Component: componentForType(f.Type),
		})
	}
	return out
}

func componentForType(fieldType string) string {
	switch fieldType {
	case "text":
		return ComponentTextarea
	case "int", "float":
		return ComponentNumber
	case "bool":
		return ComponentCheckbox
	case "datetime":
		return ComponentDateTime
	case "date":
		return ComponentDate
	default:
		return ComponentText
	}
}

// Humanize turns snake_case identifiers into readable labels.
func Humanize(name string) string {
	parts := strings.Split(strings.ReplaceAll(name, "-", "_"), "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

// Pluralize applies simple English plural rules. Hosts can override labels.
func Pluralize(word string) string {
	lower := strings.ToLower(word)
	switch {
	case strings.HasSuffix(lower, "s") || strings.HasSuffix(lower, "x") ||
		strings.HasSuffix(lower, "z") || strings.HasSuffix(lower, "ch") ||
		strings.HasSuffix(lower, "sh"):
		return word + "es"
	case strings.HasSuffix(lower, "y") && len(word) > 1 && !isVowel(rune(lower[len(lower)-2])):
		return word[:len(word)-1] + "ies"
	default:
		return word + "s"
	}
}

func isVowel(r rune) bool {
	switch r {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}

func buildNavigation(resources []*Resource) []NavGroup {
	groups := map[string][]NavItem{}
	var groupOrder []string
	for _, r := range resources {
		if r.NavHidden {
			continue
		}
		group := r.Group
		if group == "" {
			group = "General"
		}
		if _, exists := groups[group]; !exists {
			groupOrder = append(groupOrder, group)
		}
		label := r.Label
		if label == "" {
			label = Humanize(r.Name)
		}
		groups[group] = append(groups[group], NavItem{
			Name:  r.Name,
			Label: label,
			Icon:  r.Icon,
			Group: group,
			Sort:  r.NavSort,
			URL:   r.Name,
		})
	}
	out := make([]NavGroup, 0, len(groupOrder))
	for _, group := range groupOrder {
		items := groups[group]
		for i := range items {
			for j := i + 1; j < len(items); j++ {
				if items[j].Sort < items[i].Sort {
					items[i], items[j] = items[j], items[i]
				}
			}
		}
		out = append(out, NavGroup{Label: group, Items: items})
	}
	return out
}

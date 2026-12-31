package panelkit

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func validatedArticle(t *testing.T) *Resource {
	t.Helper()
	res := validArticleResource()
	if err := res.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	return res
}

func TestParseListQuerySearchSortAndPaging(t *testing.T) {
	res := validatedArticle(t)

	q, err := ParseListQuery(url.Values{
		"q":        {"halo"},
		"sort":     {"-title"},
		"per_page": {"25"},
	}, res)
	if err != nil {
		t.Fatalf("ParseListQuery: %v", err)
	}
	if q.Search != "halo" {
		t.Fatalf("search = %q", q.Search)
	}
	if q.Sort != "title" || q.SortDir != "desc" {
		t.Fatalf("sort = %q %q", q.Sort, q.SortDir)
	}
	if q.PerPage != 25 || !q.PerPageSet || !q.CursorMode {
		t.Fatalf("paging = %+v", q)
	}

	q2, err := ParseListQuery(url.Values{"sort": {"body"}, "direction": {"desc"}}, res)
	if err != nil {
		t.Fatalf("ParseListQuery asc: %v", err)
	}
	if q2.Sort != "body" || q2.SortDir != "desc" {
		t.Fatalf("sort2 = %q %q", q2.Sort, q2.SortDir)
	}

	if _, err := ParseListQuery(url.Values{"sort": {"ghost"}}, res); err == nil {
		t.Fatal("expected unknown sort field to fail")
	}
	if _, err := ParseListQuery(url.Values{"sort": {"title"}, "direction": {"sideways"}}, res); err == nil {
		t.Fatal("expected invalid direction to fail")
	}
	if _, err := ParseListQuery(url.Values{"per_page": {"abc"}}, res); err == nil {
		t.Fatal("expected invalid per_page to fail")
	}

	q3, _ := ParseListQuery(url.Values{"per_page": {"9999"}}, res)
	if q3.PerPage != 500 {
		t.Fatalf("per_page clamp = %d, want 500", q3.PerPage)
	}
}

func TestParseListQueryFilters(t *testing.T) {
	res := validatedArticle(t)

	q, err := ParseListQuery(url.Values{
		"filter[title]":       {"Halo"},
		"filter[category_id]": {"3"},
		"filter[rating][gte]": {"4.5"}, // alias of ge
		"filter[title][in]":   {"a,b ,c"},
		"filter[body][null]":  {""},
	}, res)
	if err != nil {
		t.Fatalf("filters: %v", err)
	}
	if len(q.Filters) != 5 {
		t.Fatalf("got %d filters: %#v", len(q.Filters), q.Filters)
	}

	byField := map[string]FilterValue{}
	for _, f := range q.Filters {
		byField[f.Field+":"+f.Op] = f
	}
	if f := byField["title:eq"]; f.Value != "Halo" {
		t.Fatalf("eq filter = %#v", f)
	}
	if f := byField["category_id:eq"]; f.Value != "3" {
		t.Fatalf("category filter = %#v", f)
	}
	if f := byField["rating:ge"]; f.Value != "4.5" {
		t.Fatalf("rating filter = %#v", f)
	}
	if f := byField["title:in"]; len(f.Values) != 3 || f.Values[0] != "a" || f.Values[2] != "c" {
		t.Fatalf("in filter = %#v", f)
	}
	if _, ok := byField["body:null"]; !ok {
		t.Fatalf("null filter missing: %#v", q.Filters)
	}

	if _, err := ParseListQuery(url.Values{"filter[ghost]": {"1"}}, res); err == nil {
		t.Fatal("expected unknown filter field to fail")
	}
	if _, err := ParseListQuery(url.Values{"filter[title][regex]": {"x"}}, res); err == nil {
		t.Fatal("expected unknown operator to fail")
	}
}

func TestExplicitFilterRestrictsOperators(t *testing.T) {
	res := NewResource[articleModel]("articles", "articles").
		Field("title", "string").
		Filters(Filter{Name: "title", Kind: FilterText, Operators: []string{OpEq}}).
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseListQuery(url.Values{"filter[title][like]": {"x"}}, res); err == nil {
		t.Fatal("expected like operator to be rejected by explicit filter")
	}
	if _, err := ParseListQuery(url.Values{"filter[title]": {"x"}}, res); err != nil {
		t.Fatalf("eq should be allowed: %v", err)
	}
}

func TestSchemaDerivationAndNavigation(t *testing.T) {
	res := NewResource[articleModel]("blog_posts", "blog_posts").
		Labels("Post", "Posts").
		Navigation("Blog", "file-text", 20).
		Searchable("title").
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}

	schema := res.schema("/panelkit")
	if schema.Label != "Post" || schema.PluralLabel != "Posts" {
		t.Fatalf("labels = %q %q", schema.Label, schema.PluralLabel)
	}
	if schema.Group != "Blog" || schema.Icon != "file-text" || schema.Sort != 20 {
		t.Fatalf("nav = %#v", schema)
	}
	if schema.Endpoints.List != "/panelkit/blog_posts" ||
		schema.Endpoints.Show != "/panelkit/blog_posts/{id}" ||
		schema.Endpoints.Meta != "/panelkit/meta/blog_posts" {
		t.Fatalf("endpoints = %#v", schema.Endpoints)
	}
	if !schema.Capabilities["search"] || !schema.Capabilities["cursor"] || !schema.Capabilities["create"] {
		t.Fatalf("capabilities = %#v", schema.Capabilities)
	}
	if len(schema.Columns) == 0 || schema.Columns[0].Name != "id" {
		t.Fatalf("derived columns = %#v", schema.Columns)
	}
	if len(schema.Form) == 0 {
		t.Fatal("expected derived form fields")
	}
	if schema.Form[0].Component != ComponentNumber && schema.Form[0].Name == "id" {
		// id is read-only but still derived; acceptable.
	}

	nav := buildNavigation([]*Resource{
		{Name: "a", Group: "Alpha", NavSort: 1},
		{Name: "b", Group: "Zeta", NavSort: 2},
		{Name: "c", Group: "Zeta", NavSort: 1, NavHidden: true},
	})
	if len(nav) != 2 || nav[0].Label != "Alpha" {
		t.Fatalf("nav groups = %#v", nav)
	}
	if len(nav[1].Items) != 1 || nav[1].Items[0].Name != "b" {
		t.Fatalf("zeta items = %#v", nav[1])
	}
}

func TestExplicitSchemaIsSerialized(t *testing.T) {
	min := 2.0
	res := NewResource[articleModel]("articles", "articles").
		Columns(
			Column{Name: "title", Label: "Judul", Sortable: true},
			Column{Name: "rating", Type: ColumnNumber, Align: "right"},
		).
		Form(
			FormField{Name: "title", Component: ComponentText, Required: true, MinLength: intPtr(3)},
			FormField{Name: "rating", Component: ComponentNumber, Min: &min},
		).
		Filters(Filter{Name: "rating", Kind: FilterNumber, Operators: []string{OpGt, OpLt}}).
		RowAction(RowAction[articleModel]{Name: "publish", Label: "Publish", Confirm: "Yakin?"}).
		BulkAction(BulkAction[articleModel]{Name: "archive", Label: "Archive"}).
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}

	schema := res.schema("/panelkit")
	if len(schema.Columns) != 2 || schema.Columns[0].Label != "Judul" {
		t.Fatalf("columns = %#v", schema.Columns)
	}
	if len(schema.Form) != 2 || !schema.Form[0].Required || schema.Form[0].MinLength == nil || *schema.Form[0].MinLength != 3 {
		t.Fatalf("form = %#v", schema.Form)
	}
	if len(schema.RowActions) != 1 || schema.RowActions[0].Confirm != "Yakin?" {
		t.Fatalf("row actions = %#v", schema.RowActions)
	}
	if len(schema.BulkActions) != 1 || !schema.BulkActions[0].Bulk {
		t.Fatalf("bulk actions = %#v", schema.BulkActions)
	}

	data, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"row_actions"`) || !strings.Contains(string(data), `"min_length":3`) {
		t.Fatalf("schema json missing keys: %s", data)
	}
}

func TestValidateWriteRequiredAndConstraints(t *testing.T) {
	res := NewResource[articleModel]("articles", "articles").
		Form(
			FormField{Name: "title", Required: true, MinLength: intPtr(3), Pattern: `^[A-Za-z ]+$`},
			FormField{Name: "rating", Min: floatPtr(0), Max: floatPtr(5)},
		).
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}

	errs := validateWrite(res, "create", map[string]any{})
	if errs["title"] == "" {
		t.Fatalf("expected required title error, got %#v", errs)
	}

	errs = validateWrite(res, "create", map[string]any{"title": "ab", "rating": float64(9)})
	if errs["title"] == "" || errs["rating"] == "" {
		t.Fatalf("expected length+range errors, got %#v", errs)
	}

	errs = validateWrite(res, "create", map[string]any{"title": "Halo", "rating": float64(4)})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %#v", errs)
	}

	// Partial update must not enforce required.
	errs = validateWrite(res, "update", map[string]any{"rating": float64(4)})
	if len(errs) != 0 {
		t.Fatalf("update should be partial, got %#v", errs)
	}
}

func TestValidateWriteOptions(t *testing.T) {
	res := NewResource[articleModel]("articles", "articles").
		Form(FormField{
			Name:    "category_id",
			Options: []Option{{Value: "1", Label: "Satu"}, {Value: "2", Label: "Dua"}},
		}).
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}
	if errs := validateWrite(res, "create", map[string]any{"category_id": float64(9)}); errs["category_id"] == "" {
		t.Fatalf("expected option error, got %#v", errs)
	}
	if errs := validateWrite(res, "create", map[string]any{"category_id": float64(1)}); len(errs) != 0 {
		t.Fatalf("valid option rejected: %#v", errs)
	}
}

func TestSchemaDeclarationValidation(t *testing.T) {
	cases := []struct {
		name string
		res  *Resource
		want string
	}{
		{
			"unknown column",
			NewResource[articleModel]("articles", "articles").Columns(Column{Name: "ghost"}).Build(),
			"column",
		},
		{
			"unknown form field",
			NewResource[articleModel]("articles", "articles").Form(FormField{Name: "ghost"}).Build(),
			"form field",
		},
		{
			"bad pattern",
			NewResource[articleModel]("articles", "articles").
				Form(FormField{Name: "title", Pattern: "["}).Build(),
			"invalid pattern",
		},
		{
			"unknown filter field",
			NewResource[articleModel]("articles", "articles").
				Filters(Filter{Name: "ghost", Kind: FilterText}).Build(),
			"filter",
		},
		{
			"duplicate action",
			NewResource[articleModel]("articles", "articles").
				RowAction(RowAction[articleModel]{Name: "go"}).
				RowAction(RowAction[articleModel]{Name: "go"}).Build(),
			"duplicate row action",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.res.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate() error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestBulkIDsConversion(t *testing.T) {
	res := validatedArticle(t)
	ids, err := bulkIDs(res, map[string]any{"ids": []any{float64(1), json.Number("2"), "3"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 3 {
		t.Fatalf("ids = %#v", ids)
	}
	if _, ok := ids[0].(int64); !ok {
		t.Fatalf("expected int64 conversion, got %T", ids[0])
	}

	if _, err := bulkIDs(res, map[string]any{}); err == nil {
		t.Fatal("expected missing ids error")
	}
	if _, err := bulkIDs(res, map[string]any{"ids": []any{}}); err == nil {
		t.Fatal("expected empty ids error")
	}
}

func TestHumanizeAndPluralize(t *testing.T) {
	if got := Humanize("author_id"); got != "Author Id" {
		t.Fatalf("Humanize = %q", got)
	}
	cases := map[string]string{
		"Post":     "Posts",
		"Category": "Categories",
		"Box":      "Boxes",
		"Status":   "Statuses",
		"Party":    "Parties",
	}
	for in, want := range cases {
		if got := Pluralize(in); got != want {
			t.Errorf("Pluralize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWritableAlwaysBlocksProtectedColumns(t *testing.T) {
	res := NewResource[articleModel]("articles", "articles").
		ReadOnly("title").
		Sensitive("body").
		AllowCreate("id", "title", "body", "category_id").
		AllowUpdate("title", "body", "rating").
		Build()
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}

	create := res.writable("create")
	for _, blocked := range []string{"id", "title", "body"} {
		if containsString(create, blocked) {
			t.Fatalf("create writable %v must not contain %q", create, blocked)
		}
	}
	if !containsString(create, "category_id") {
		t.Fatalf("create writable should keep category_id: %v", create)
	}

	update := res.writable("update")
	for _, blocked := range []string{"title", "body"} {
		if containsString(update, blocked) {
			t.Fatalf("update writable %v must not contain %q", update, blocked)
		}
	}
	if !containsString(update, "rating") {
		t.Fatalf("update writable should keep rating: %v", update)
	}
}

func TestResourceNameValidation(t *testing.T) {
	bad := NewResource[articleModel]("Bad Name", "articles").Build()
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "URL-safe") {
		t.Fatalf("expected slug error, got %v", err)
	}
	reserved := NewResource[articleModel]("meta", "meta").Build()
	if err := reserved.Validate(); err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("expected reserved error, got %v", err)
	}
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func intPtr(n int) *int           { return &n }
func floatPtr(f float64) *float64 { return &f }

package panelkit

import (
	"strings"
	"testing"
)

type articleModel struct {
	ID         int64   `json:"id"`
	Title      string  `json:"title"`
	Body       string  `json:"body"`
	CategoryID int64   `json:"category_id"`
	AuthorID   int64   `json:"author_id"`
	Rating     float64 `json:"rating"`
}

type categoryModel struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func validArticleResource() *Resource {
	return NewResource[articleModel]("articles", "articles").
		BelongsTo("category", "categories").
		BelongsTo("author", "authors").
		AllowCreate("title", "body", "category_id", "author_id").
		AllowUpdate("title", "body", "rating").
		Searchable("title", "body").
		Build()
}

func TestBuilderAcceptsValidResource(t *testing.T) {
	if err := validArticleResource().Validate(); err != nil {
		t.Fatalf("expected valid resource, got %v", err)
	}
}

func TestTypoRelationListsValidAlternatives(t *testing.T) {
	resource := NewResource[articleModel]("articles", "articles").
		BelongsTo("categry", "categories").
		Build()
	err := New(resource).Validate()
	if err == nil {
		t.Fatal("expected unknown relation to fail startup validation")
	}
	msg := err.Error()
	if !strings.Contains(msg, "categry") {
		t.Fatalf("error must name the typo relation, got %q", msg)
	}
	if !strings.Contains(msg, "valid relations") {
		t.Fatalf("error must list valid relations, got %q", msg)
	}
	if !strings.Contains(msg, "category") || !strings.Contains(msg, "author") {
		t.Fatalf("alternatives should include category and author, got %q", msg)
	}
}

func TestCompositePrimaryKeyRejected(t *testing.T) {
	resource := NewResource[articleModel]("article_versions", "article_versions").
		PrimaryKey("article_id", "version").
		Build()
	err := New(resource).Validate()
	if err == nil {
		t.Fatal("expected composite primary key rejection")
	}
	if !strings.Contains(err.Error(), "composite primary key") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuilderChainsDoNotMutateBase(t *testing.T) {
	base := NewResource[articleModel]("articles", "articles").
		Field("title", "string")
	withBody := base.Field("body", "text")
	restricted := base.AllowCreate("title")

	if len(base.res.Fields) != 1 {
		t.Fatalf("base builder mutated: %d fields", len(base.res.Fields))
	}
	if len(withBody.res.Fields) != 2 {
		t.Fatalf("chained builder should carry appended field, got %d", len(withBody.res.Fields))
	}
	if len(base.res.AllowCreate) != 0 {
		t.Fatal("AllowCreate mutated the base builder")
	}
	if len(restricted.res.AllowCreate) != 1 || restricted.res.AllowCreate[0] != "title" {
		t.Fatalf("unexpected allowlist: %#v", restricted.res.AllowCreate)
	}
	if len(withBody.res.AllowCreate) != 0 {
		t.Fatal("sibling chain inherited AllowCreate")
	}
}

func TestAllowlistColumnMustExist(t *testing.T) {
	resource := NewResource[articleModel]("articles", "articles").
		AllowCreate("title", "ghost_column").
		Build()
	err := New(resource).Validate()
	if err == nil || !strings.Contains(err.Error(), "ghost_column") {
		t.Fatalf("expected unknown allowlist column error, got %v", err)
	}
}

func TestDuplicateFieldRejected(t *testing.T) {
	resource := NewResource[articleModel]("articles", "articles").
		Field("title", "string").
		Field("title", "string").
		Build()
	if err := New(resource).Validate(); err == nil {
		t.Fatal("expected duplicate field error")
	}
}

func TestPackageRejectsDuplicateResourceNames(t *testing.T) {
	first := NewResource[articleModel]("shared", "articles").Build()
	second := NewResource[categoryModel]("shared", "categories").Build()
	err := New(first, second).Validate()
	if err == nil || !strings.Contains(err.Error(), "duplicate resource") {
		t.Fatalf("expected duplicate resource error, got %v", err)
	}
}

func TestRoutePrefixNormalization(t *testing.T) {
	cases := map[string]string{
		"":         DefaultRoutePrefix,
		"/admin":   "/admin",
		"admin":    "/admin",
		"/admin/":  "/admin",
		"admin/v2": "/admin/v2",
	}
	for input, want := range cases {
		pkg := &Package{RoutePrefix: input}
		if got := pkg.Prefix(); got != want {
			t.Errorf("Prefix(%q) = %q, want %q", input, got, want)
		}
	}
}

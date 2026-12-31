package blog_test

import (
	"testing"

	"github.com/adptra01/panelkit"
	"github.com/adptra01/panelkit/examples/blog"
	"github.com/adptra01/panelkit/panelkittest"
)

func TestBlogResourcesValidate(t *testing.T) {
	pkg := blog.Package()
	panelkittest.ValidPackage(t, pkg)
	if len(pkg.Resources) != 3 {
		t.Fatalf("expected 3 resources, got %d", len(pkg.Resources))
	}
}

func TestBlogRejectsTypoRelation(t *testing.T) {
	bad := panelkit.NewResource[blog.Post]("broken_posts", "broken_posts").
		BelongsTo("authr", "authors").
		Build()
	panelkittest.ErrorContains(t, bad.Validate(), "unknown relation", "valid relations", "author")
}

func TestPostSchemaCarriesFilamentStyleMetadata(t *testing.T) {
	posts := blog.Resources()[2]
	if posts.Name != "posts" {
		t.Fatalf("third resource = %q, want posts", posts.Name)
	}
	if posts.Group != "Blog" || posts.Label != "Post" || posts.PluralLabel != "Posts" {
		t.Fatalf("navigation/labels not set: %#v", posts)
	}
	if len(posts.Columns) != 5 {
		t.Fatalf("columns = %d, want 5", len(posts.Columns))
	}
	if len(posts.FormFields) != 6 {
		t.Fatalf("form fields = %d, want 6", len(posts.FormFields))
	}
	if len(posts.Filters) != 2 {
		t.Fatalf("filters = %d, want 2", len(posts.Filters))
	}
	if len(posts.RowActions) != 1 || posts.RowActions[0].Name != "publish" {
		t.Fatalf("row actions = %#v", posts.RowActions)
	}
	if len(posts.BulkActions) != 1 || !posts.BulkActions[0].Bulk {
		t.Fatalf("bulk actions = %#v", posts.BulkActions)
	}
	if len(posts.RequiredCols) != 4 {
		t.Fatalf("required = %#v", posts.RequiredCols)
	}
}

func TestCategorySupportsSoftDelete(t *testing.T) {
	pkg := blog.Package()
	panelkittest.ValidPackage(t, pkg)
	categories := pkg.Resources[1]
	if categories.Name != "categories" {
		t.Fatalf("second resource = %q, want categories", categories.Name)
	}
	if !categories.SoftDelete || categories.SoftDeleteColumn != "deleted_at" {
		t.Fatalf("soft delete config = %v %q", categories.SoftDelete, categories.SoftDeleteColumn)
	}
	found := false
	for _, field := range categories.Fields {
		if field.Name == "deleted_at" {
			found = field.ReadOnly
			break
		}
	}
	if !found {
		t.Fatalf("deleted_at field must be derived and read-only: %#v", categories.Fields)
	}
}

func TestPublishActionRunsOnRecord(t *testing.T) {
	post := &blog.Post{ID: 7, Status: "draft"}
	result, err := blog.PublishPost(nil, post, nil)
	if err != nil {
		t.Fatal(err)
	}
	if post.Status != "published" || !post.Published {
		t.Fatalf("post not updated: %#v", post)
	}
	if result == nil {
		t.Fatal("expected action result")
	}
}

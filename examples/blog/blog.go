// Package blog is a neutral reference consumer of panelkit: a small
// publishing admin with authors, categories and posts.
package blog

import (
	"context"
	"time"

	"github.com/adptra01/panelkit"
)

type Author struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Category struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type Post struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Status     string    `json:"status"`
	AuthorID   int64     `json:"author_id"`
	CategoryID *int64    `json:"category_id"`
	ViewCount  int64     `json:"view_count"`
	Published  bool      `json:"published"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Resources declares the publishing admin surface.
func Resources() []*panelkit.Resource {
	return []*panelkit.Resource{
		panelkit.NewResource[Author]("authors", "authors").
			AllowCreate("name", "email").
			AllowUpdate("name", "email").
			Searchable("name", "email").
			Build(),
		panelkit.NewResource[Category]("categories", "categories").
			AllowCreate("name", "slug").
			AllowUpdate("name", "slug").
			Searchable("name", "slug").
			SoftDelete().
			Build(),
		postsResource(),
	}
}

func postsResource() *panelkit.Resource {
	titleMax := 160
	return panelkit.NewResource[Post]("posts", "posts").
		Labels("Post", "Posts").
		Navigation("Blog", "file-text", 30).
		BelongsTo("author", "authors").
		BelongsTo("category", "categories").
		AllowCreate("title", "body", "status", "author_id", "category_id", "published").
		AllowUpdate("title", "body", "status", "category_id", "published").
		Searchable("title", "body", "status").
		Required("title", "body", "status", "author_id").
		Columns(
			panelkit.Column{Name: "title", Label: "Title", Sortable: true},
			panelkit.Column{Name: "status", Type: panelkit.ColumnBadge, Sortable: true,
				Options: map[string]string{"draft": "Draft", "published": "Published", "archived": "Archived"},
				Colors:  map[string]string{"draft": "gray", "published": "green", "archived": "amber"}},
			panelkit.Column{Name: "view_count", Type: panelkit.ColumnNumber, Align: "right", Sortable: true},
			panelkit.Column{Name: "published", Type: panelkit.ColumnBool, Sortable: true},
			panelkit.Column{Name: "created_at", Type: panelkit.ColumnDateTime, Sortable: true},
		).
		Form(
			panelkit.FormField{Name: "title", Component: panelkit.ComponentText, Required: true, MaxLength: &titleMax, ColSpan: 2},
			panelkit.FormField{Name: "body", Component: panelkit.ComponentTextarea, Required: true, Rows: 6, ColSpan: 2},
			panelkit.FormField{Name: "status", Component: panelkit.ComponentSelect, Required: true,
				Options: []panelkit.Option{
					{Value: "draft", Label: "Draft"},
					{Value: "published", Label: "Published"},
					{Value: "archived", Label: "Archived"},
				}},
			panelkit.FormField{Name: "author_id", Component: panelkit.ComponentNumber, Required: true},
			panelkit.FormField{Name: "category_id", Component: panelkit.ComponentNumber},
			panelkit.FormField{Name: "published", Component: panelkit.ComponentCheckbox},
		).
		Filters(
			panelkit.Filter{Name: "status", Kind: panelkit.FilterSelect,
				Operators: []string{panelkit.OpEq, panelkit.OpIn},
				Options: []panelkit.Option{
					{Value: "draft", Label: "Draft"},
					{Value: "published", Label: "Published"},
					{Value: "archived", Label: "Archived"},
				}},
			panelkit.Filter{Name: "published", Kind: panelkit.FilterBoolean,
				Operators: []string{panelkit.OpEq}},
		).
		RowAction(panelkit.RowAction[Post]{
			Name:    "publish",
			Label:   "Publish",
			Color:   "success",
			Confirm: "Publish this post?",
			Handle:  PublishPost,
		}).
		BulkAction(panelkit.BulkAction[Post]{
			Name:    "archive",
			Label:   "Archive selected",
			Color:   "warning",
			Confirm: "Archive the selected posts?",
			Handle:  ArchivePosts,
		}).
		Build()
}

// PublishPost is the host-owned action. Persistence (model.Update, events,
// audit) stays in the host; the runtime only loads and authorizes the record.
func PublishPost(_ context.Context, post *Post, _ map[string]any) (any, error) {
	post.Status = "published"
	post.Published = true
	return map[string]any{"id": post.ID, "status": post.Status}, nil
}

// ArchivePosts is the bulk counterpart of PublishPost.
func ArchivePosts(_ context.Context, posts []Post, _ map[string]any) (any, error) {
	ids := make([]int64, 0, len(posts))
	for i := range posts {
		posts[i].Status = "archived"
		ids = append(ids, posts[i].ID)
	}
	return map[string]any{"archived": ids, "count": len(ids)}, nil
}

// Package returns the panelkit package mounted by the example host.
func Package() *panelkit.Package {
	return panelkit.New(Resources()...)
}

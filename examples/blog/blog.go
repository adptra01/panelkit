// Package blog is a neutral reference consumer of panelkit: a small
// publishing admin with authors, categories and posts.
package blog

import (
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
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
			Build(),
		panelkit.NewResource[Post]("posts", "posts").
			BelongsTo("author", "authors").
			BelongsTo("category", "categories").
			AllowCreate("title", "body", "status", "author_id", "category_id", "published").
			AllowUpdate("title", "body", "status", "category_id", "published").
			Searchable("title", "body", "status").
			Build(),
	}
}

// Package returns the panelkit package mounted by the example host.
func Package() *panelkit.Package {
	return panelkit.New(Resources()...)
}

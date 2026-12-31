package docsnippets

import (
	"context"

	"github.com/adptra01/panelkit"
)

// Snippet: #fitur-v020 (row action & bulk action)
// Snippet: #referensi (RowAction, BulkAction)

// PublishPost is the typed per-record action handler.
func PublishPost(_ context.Context, post *Post, _ map[string]any) (any, error) {
	post.Status = "published"
	post.Published = true
	return map[string]any{"id": post.ID, "status": post.Status}, nil
}

// ArchivePosts is the typed bulk action handler.
func ArchivePosts(_ context.Context, posts []Post, _ map[string]any) (any, error) {
	ids := make([]int64, 0, len(posts))
	for i := range posts {
		posts[i].Status = "archived"
		ids = append(ids, posts[i].ID)
	}
	return map[string]any{"archived": ids, "count": len(ids)}, nil
}

// PostActionsResource declares the row and bulk actions described in the
// v0.2.0 feature section and API reference.
func PostActionsResource() *panelkit.Resource {
	return panelkit.NewResource[Post]("posts", "posts").
		AllowCreate("title", "body", "status", "author_id", "category_id", "published").
		AllowUpdate("title", "body", "status", "category_id", "published").
		Searchable("title", "body").
		RowAction(panelkit.RowAction[Post]{
			Name:          "publish",
			Label:         "Publish",
			Icon:          "send",
			Color:         "success",
			Confirm:       "Publish this post?",
			ConfirmButton: "Publish",
			Handle:        PublishPost,
		}).
		BulkAction(panelkit.BulkAction[Post]{
			Name:          "archive",
			Label:         "Archive selected",
			Icon:          "archive",
			Color:         "warning",
			Confirm:       "Archive the selected posts?",
			ConfirmButton: "Archive",
			Handle:        ArchivePosts,
		}).
		Build()
}

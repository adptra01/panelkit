package docsnippets

import "github.com/adptra01/panelkit"

// Snippet: #schema-contract (PanelSchema / ResourceSchema shapes)
// Snippet: #referensi (Labels, Navigation, Columns, Form, Filters, Option)
// Snippet: #fitur-v020 (schema metadata)

// PostSchemaResource declares the schema-driven metadata shown in the
// contract examples: navigation, table columns, form fields and filters.
func PostSchemaResource() *panelkit.Resource {
	titleMax := 160
	return panelkit.NewResource[Post]("posts", "posts").
		Labels("Post", "Posts").
		Navigation("Blog", "file-text", 30).
		BelongsTo("author", "authors").
		BelongsTo("category", "categories").
		AllowCreate("title", "body", "status", "author_id", "category_id", "published").
		AllowUpdate("title", "body", "status", "category_id", "published").
		Searchable("title", "body").
		Required("title", "body", "status", "author_id").
		Sensitive("view_count").
		Columns(
			panelkit.Column{Name: "title", Label: "Title", Sortable: true, Searchable: true},
			panelkit.Column{
				Name: "status", Type: panelkit.ColumnBadge, Sortable: true,
				Options: map[string]string{"draft": "Draft", "published": "Published"},
				Colors:  map[string]string{"draft": "gray", "published": "green"},
			},
			panelkit.Column{Name: "published", Type: panelkit.ColumnBool, Sortable: true},
			panelkit.Column{Name: "view_count", Type: panelkit.ColumnNumber, Align: "right", Sortable: true},
		).
		Form(
			panelkit.FormField{Name: "title", Component: panelkit.ComponentText, Required: true, MaxLength: &titleMax, ColSpan: 2},
			panelkit.FormField{Name: "body", Component: panelkit.ComponentTextarea, Required: true, Rows: 6, ColSpan: 2},
			panelkit.FormField{
				Name: "status", Component: panelkit.ComponentSelect, Required: true,
				Options: []panelkit.Option{
					{Value: "draft", Label: "Draft"},
					{Value: "published", Label: "Published"},
				},
			},
			panelkit.FormField{Name: "author_id", Component: panelkit.ComponentNumber, Required: true},
			panelkit.FormField{Name: "category_id", Component: panelkit.ComponentNumber},
			panelkit.FormField{Name: "published", Component: panelkit.ComponentCheckbox},
		).
		Filters(
			panelkit.Filter{
				Name: "status", Kind: panelkit.FilterSelect,
				Operators: []string{panelkit.OpEq, panelkit.OpIn},
				Options: []panelkit.Option{
					{Value: "draft", Label: "Draft"},
					{Value: "published", Label: "Published"},
				},
			},
			panelkit.Filter{Name: "published", Kind: panelkit.FilterBoolean, Operators: []string{panelkit.OpEq}},
			panelkit.Filter{Name: "created_at", Kind: panelkit.FilterDate, Operators: []string{panelkit.OpGe, panelkit.OpLe}},
		).
		RowAction(panelkit.RowAction[Post]{
			Name: "publish", Label: "Publish", Icon: "send", Color: "success",
			Confirm: "Publish this post?", ConfirmButton: "Publish", Handle: PublishPost,
		}).
		BulkAction(panelkit.BulkAction[Post]{
			Name: "archive", Label: "Archive selected", Icon: "archive", Color: "warning",
			Confirm: "Archive the selected posts?", ConfirmButton: "Archive", Handle: ArchivePosts,
		}).
		Build()
}

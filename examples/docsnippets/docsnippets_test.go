package docsnippets_test

import (
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/adptra01/panelkit"
	"github.com/adptra01/panelkit/examples/docsnippets"
	"github.com/adptra01/panelkit/panelkittest"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func serveResponse(t *testing.T, res *web.Response, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	kernel := &web.Kernel{Handler: func(*web.Request) *web.Response { return res }}
	rec := httptest.NewRecorder()
	kernel.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func decodeBody(t *testing.T, res *web.Response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.Body, &body); err != nil {
		t.Fatalf("response body is not JSON: %v (%s)", err, res.Body)
	}
	return body
}

func fieldsByName(res *panelkit.Resource) map[string]panelkit.Field {
	out := make(map[string]panelkit.Field, len(res.Fields))
	for _, field := range res.Fields {
		out[field.Name] = field
	}
	return out
}

// Snippet: #testkit (admin/resources_test.go)
func TestTestkitSnippet(t *testing.T) {
	panelkittest.ValidPackage(t, docsnippets.QuickstartPackage())

	bad := panelkit.NewResource[docsnippets.Article]("articles", "articles").
		BelongsTo("autor", "authors"). // typo disengaja
		Build()
	panelkittest.ErrorContains(t, bad.Validate(),
		"unknown relation", "valid relations")
}

// Snippet: #mulai
func TestQuickstartSnippet(t *testing.T) {
	pkg := docsnippets.QuickstartPackage()
	panelkittest.ValidPackage(t, pkg)
	if pkg.Prefix() != "/panelkit" {
		t.Fatalf("default prefix = %q, want /panelkit", pkg.Prefix())
	}
	if len(pkg.Resources) != 1 || pkg.Resources[0].Name != "articles" {
		t.Fatalf("resources = %#v", pkg.Resources)
	}
	res := pkg.Resources[0]
	if err := res.Authorize(context.Background(), "viewAny"); err != nil {
		t.Fatalf("viewAny policy = %v", err)
	}
	if err := res.Authorize(context.Background(), "delete"); err == nil {
		t.Fatal("delete policy should reject")
	}
	fields := fieldsByName(res)
	if f, ok := fields["category_id"]; !ok || !f.Nullable {
		t.Fatalf("category_id should derive as nullable: %#v", fields["category_id"])
	}
	if f, ok := fields["id"]; !ok || !f.ReadOnly {
		t.Fatalf("id should derive as read-only: %#v", fields["id"])
	}
	if _, ok := fields["created_at"]; ok {
		t.Fatal("created_at should be skipped by field derivation")
	}
}

// Snippet: #resource-builder
func TestBuilderSnippet(t *testing.T) {
	post := docsnippets.BuilderPostResource()
	if err := post.Validate(); err != nil {
		t.Fatalf("BuilderPostResource must validate: %v", err)
	}
	fields := fieldsByName(post)
	if f, ok := fields["category_id"]; !ok || !f.Nullable {
		t.Fatalf("category_id nullable flag missing: %#v", fields["category_id"])
	}
	if f, ok := fields["body"]; !ok || !f.ReadOnly {
		t.Fatalf("body read-only flag missing: %#v", fields["body"])
	}
	if _, ok := fields["author_id"]; !ok {
		t.Fatalf("author_id field missing after correction: %#v", post.Fields)
	}
	if len(post.Relations) != 2 {
		t.Fatalf("relations = %#v", post.Relations)
	}
	if err := post.Authorize(context.Background(), "delete"); err == nil {
		t.Fatal("post delete policy should reject")
	}

	// Reproduce the published snippet literally (without Field("author_id"))
	// to prove why the site copy needed that column before it validates.
	rawSite := panelkit.NewResource[docsnippets.Post]("posts", "posts").
		Field("title", "string").
		Field("body", "string").
		Field("status", "string").
		Field("published", "bool").
		Field("category_id", "int").
		Nullable("category_id").
		ReadOnly("body").
		BelongsTo("author", "authors").
		BelongsTo("category", "categories").
		AllowCreate("title", "body", "status", "category_id", "published").
		AllowUpdate("title", "status", "published").
		Searchable("title", "body").
		PrimaryKey("id").
		WithPolicy(docsnippets.PostPolicy).
		Build()
	err := rawSite.Validate()
	if err == nil {
		t.Fatal("raw site resource-builder snippet unexpectedly validated")
	}
	if !strings.Contains(err.Error(), `unknown relation "author"`) {
		t.Fatalf("raw site error = %v, want author relation error", err)
	}
}

// Snippet: #field
func TestDerivedFieldSnippet(t *testing.T) {
	res := docsnippets.DerivedProductResource()
	if err := res.Validate(); err != nil {
		t.Fatalf("DerivedProductResource must validate: %v", err)
	}
	fields := fieldsByName(res)
	if len(fields) != 5 {
		t.Fatalf("derived fields = %#v, want 5 (id,sku,name,price_cents,active)", fields)
	}
	if fields["id"].ReadOnly != true {
		t.Fatalf("id must be read-only: %#v", fields["id"])
	}
	if fields["price_cents"].Type != "int" || fields["active"].Type != "bool" || fields["sku"].Type != "string" {
		t.Fatalf("field types = %#v", fields)
	}
	if _, ok := fields["created_at"]; ok {
		t.Fatal("created_at must be skipped")
	}
	if _, ok := fields["updated_at"]; ok {
		t.Fatal("updated_at must be skipped")
	}
}

// Snippet: #allowlist
func TestAllowlistSnippet(t *testing.T) {
	audit := docsnippets.AuditLogResource()
	if err := audit.Validate(); err != nil {
		t.Fatalf("AuditLogResource must validate: %v", err)
	}
	if !audit.ReadOnly {
		t.Fatal("AuditLogResource must be read-only")
	}
	if len(audit.AllowCreate) != 0 || len(audit.AllowUpdate) != 0 {
		t.Fatalf("view-only allowlists = %#v %#v", audit.AllowCreate, audit.AllowUpdate)
	}
	req := httptest.NewRequest(http.MethodPost, "/panelkit/audit-logs", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	resp := audit.Handlers.Create(web.NewRequest(req))
	if resp.Status != http.StatusMethodNotAllowed {
		t.Fatalf("view-only create status = %d, want 405 (body %s)", resp.Status, resp.Body)
	}

	article := docsnippets.ArticleAllowlistResource()
	if err := article.Validate(); err != nil {
		t.Fatalf("ArticleAllowlistResource must validate: %v", err)
	}
	if got := strings.Join(article.AllowCreate, ","); got != "title,body,author_id" {
		t.Fatalf("AllowCreate = %q", got)
	}
	if got := strings.Join(article.AllowUpdate, ","); got != "title,body" {
		t.Fatalf("AllowUpdate = %q", got)
	}
}

// Snippet: #relasi
func TestRelationSnippet(t *testing.T) {
	item := docsnippets.OrderItemResource()
	if err := item.Validate(); err != nil {
		t.Fatalf("OrderItemResource must validate: %v", err)
	}
	if len(item.Relations) != 2 {
		t.Fatalf("relations = %#v", item.Relations)
	}
	relations := map[string]string{}
	for _, rel := range item.Relations {
		relations[rel.Name] = rel.Target
	}
	if relations["order"] != "orders" || relations["product"] != "products" {
		t.Fatalf("relations = %#v", relations)
	}
}

// Snippet: #policy
func TestPolicySnippet(t *testing.T) {
	invoice := docsnippets.InvoiceResource()
	if err := invoice.Validate(); err != nil {
		t.Fatalf("InvoiceResource must validate: %v", err)
	}

	cashier := auth.WithUser(context.Background(), &docsnippets.AdminUser{ID: 1, Role: "CASHIER"})
	if err := invoice.Authorize(cashier, "view"); err != nil {
		t.Fatalf("cashier view should be allowed: %v", err)
	}
	if err := invoice.Authorize(cashier, "create"); err != nil {
		t.Fatalf("cashier create should be allowed: %v", err)
	}
	if err := invoice.Authorize(cashier, "delete"); err == nil {
		t.Fatal("cashier delete should be forbidden")
	}

	admin := auth.WithUser(context.Background(), &docsnippets.AdminUser{ID: 2, Role: "ADMIN"})
	if err := invoice.Authorize(admin, "delete"); err != nil {
		t.Fatalf("admin delete should be allowed: %v", err)
	}
	if err := invoice.Authorize(admin, "unknown"); err == nil {
		t.Fatal("unknown action should be rejected")
	}
}

// Snippet: #schema-contract, #referensi, #fitur-v020
func TestSchemaAndActionsSnippet(t *testing.T) {
	post := docsnippets.PostSchemaResource()
	if err := post.Validate(); err != nil {
		t.Fatalf("PostSchemaResource must validate: %v", err)
	}
	fields := fieldsByName(post)
	if !fields["view_count"].Sensitive {
		t.Fatalf("view_count should be sensitive: %#v", fields["view_count"])
	}

	pkg := panelkit.New(post)
	resp := pkg.MetaIndex(web.NewRequest(httptest.NewRequest(http.MethodGet, "/panelkit/meta", nil)))
	var doc struct {
		Name   string `json:"name"`
		Prefix string `json:"prefix"`
		Nav    []struct {
			Label string `json:"label"`
			Items []struct {
				Name string `json:"name"`
			} `json:"items"`
		} `json:"navigation"`
		Resources []struct {
			Name         string            `json:"name"`
			Label        string            `json:"label"`
			PluralLabel  string            `json:"plural_label"`
			Group        string            `json:"group"`
			Icon         string            `json:"icon"`
			Sort         int               `json:"sort"`
			PrimaryKey   string            `json:"primary_key"`
			ReadOnly     bool              `json:"read_only"`
			Searchable   []string          `json:"searchable"`
			Capabilities map[string]bool   `json:"capabilities"`
			Endpoints    map[string]string `json:"endpoints"`
			Columns      []map[string]any  `json:"columns"`
			Form         []map[string]any  `json:"form"`
			Filters      []map[string]any  `json:"filters"`
			RowActions   []struct {
				Name string `json:"name"`
			} `json:"row_actions"`
			BulkActions []struct {
				Name string `json:"name"`
				Bulk bool   `json:"bulk"`
			} `json:"bulk_actions"`
			Relations []struct {
				Name   string `json:"name"`
				Target string `json:"target"`
			} `json:"relations"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(resp.Body, &doc); err != nil {
		t.Fatalf("meta body invalid: %v (%s)", err, resp.Body)
	}
	if doc.Name != "Panelkit" || doc.Prefix != "/panelkit" {
		t.Fatalf("panel schema = %+v", doc)
	}
	if len(doc.Resources) != 1 {
		t.Fatalf("resources = %+v", doc.Resources)
	}
	r := doc.Resources[0]
	if r.Name != "posts" || r.Label != "Post" || r.PluralLabel != "Posts" ||
		r.Group != "Blog" || r.Icon != "file-text" || r.Sort != 30 ||
		r.PrimaryKey != "id" || r.ReadOnly {
		t.Fatalf("resource schema metadata = %+v", r)
	}
	if strings.Join(r.Searchable, ",") != "title,body" {
		t.Fatalf("searchable = %#v", r.Searchable)
	}
	for _, capability := range []string{"create", "update", "delete", "search", "cursor", "filters", "sort", "actions"} {
		if !r.Capabilities[capability] {
			t.Fatalf("capability %q missing: %#v", capability, r.Capabilities)
		}
	}
	if r.Endpoints["list"] != "/panelkit/posts" ||
		r.Endpoints["show"] != "/panelkit/posts/{id}" ||
		r.Endpoints["meta"] != "/panelkit/meta/posts" {
		t.Fatalf("endpoints = %#v", r.Endpoints)
	}
	if len(r.Columns) != 4 || len(r.Form) != 6 || len(r.Filters) != 3 {
		t.Fatalf("schema counts: columns=%d form=%d filters=%d", len(r.Columns), len(r.Form), len(r.Filters))
	}
	if len(r.RowActions) != 1 || r.RowActions[0].Name != "publish" {
		t.Fatalf("row_actions = %#v", r.RowActions)
	}
	if len(r.BulkActions) != 1 || r.BulkActions[0].Name != "archive" || !r.BulkActions[0].Bulk {
		t.Fatalf("bulk_actions = %#v", r.BulkActions)
	}
	if len(r.Relations) != 2 {
		t.Fatalf("relations = %#v", r.Relations)
	}
	if len(doc.Nav) != 1 || doc.Nav[0].Label != "Blog" || len(doc.Nav[0].Items) != 1 || doc.Nav[0].Items[0].Name != "posts" {
		t.Fatalf("navigation = %#v", doc.Nav)
	}

	metaReq := httptest.NewRequest(http.MethodGet, "/panelkit/meta/posts", nil)
	metaReq.SetPathValue("resource", "posts")
	metaResp := pkg.MetaResource(web.NewRequest(metaReq))
	var single struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(metaResp.Body, &single); err != nil {
		t.Fatalf("meta resource body invalid: %v", err)
	}
	if single.Name != "posts" {
		t.Fatalf("meta resource name = %q", single.Name)
	}

	actions := docsnippets.PostActionsResource()
	if err := actions.Validate(); err != nil {
		t.Fatalf("PostActionsResource must validate: %v", err)
	}
	if len(actions.RowActions) != 1 || actions.RowActions[0].Name != "publish" ||
		actions.RowActions[0].Confirm == "" || actions.RowActions[0].ConfirmButton != "Publish" {
		t.Fatalf("row actions = %#v", actions.RowActions)
	}
	if len(actions.BulkActions) != 1 || actions.BulkActions[0].Name != "archive" || !actions.BulkActions[0].Bulk {
		t.Fatalf("bulk actions = %#v", actions.BulkActions)
	}

	sample := docsnippets.Post{ID: 7, Status: "draft"}
	result, err := docsnippets.PublishPost(context.Background(), &sample, nil)
	if err != nil || sample.Status != "published" || !sample.Published || result == nil {
		t.Fatalf("PublishPost = %v, %#v", err, sample)
	}
	bulk := []docsnippets.Post{{ID: 1, Status: "published"}, {ID: 2, Status: "draft"}}
	bulkResult, err := docsnippets.ArchivePosts(context.Background(), bulk, nil)
	if err != nil || bulkResult == nil || bulk[0].Status != "archived" || bulk[1].Status != "archived" {
		t.Fatalf("ArchivePosts = %v, %#v", err, bulk)
	}

	missingReq := httptest.NewRequest(http.MethodPost, "/panelkit/posts/1/actions/missing", nil)
	missingReq.SetPathValue("action", "missing")
	missingResp := actions.DispatchRowAction(web.NewRequest(missingReq))
	if missingResp.Status != http.StatusNotFound {
		t.Fatalf("unknown action status = %d, want 404", missingResp.Status)
	}
}

// Snippet: #kursor, #fitur-v020, #error-envelope
func TestQueryAndCursorSnippet(t *testing.T) {
	pkg := docsnippets.QuickstartPackage()
	panelkittest.ValidPackage(t, pkg)
	res := pkg.Resources[0]

	req := httptest.NewRequest(http.MethodGet,
		"/panelkit/articles?q=halo&sort=-title&per_page=2&filter%5Bstatus%5D%5Beq%5D=published&filter%5Btitle%5D%5Bcontains%5D=Hal", nil)
	q, errResp := docsnippets.ArticleListQuery(web.NewRequest(req), res)
	if errResp != nil {
		t.Fatalf("valid query rejected: %s", errResp.Body)
	}
	if q.Search != "halo" || q.Sort != "title" || q.SortDir != "desc" ||
		q.PerPage != 2 || !q.PerPageSet || !q.CursorMode {
		t.Fatalf("parsed query = %+v", q)
	}
	filters := map[string]panelkit.FilterValue{}
	for _, f := range q.Filters {
		filters[f.Field+":"+f.Op] = f
	}
	if f, ok := filters["status:eq"]; !ok || f.Value != "published" {
		t.Fatalf("status filter = %#v", q.Filters)
	}
	if f, ok := filters["title:like"]; !ok || f.Value != "Hal" {
		t.Fatalf("title contains filter = %#v", q.Filters)
	}

	badReq := httptest.NewRequest(http.MethodGet, "/panelkit/articles?filter%5Bghost%5D=1", nil)
	_, badResp := docsnippets.ArticleListQuery(web.NewRequest(badReq), res)
	if badResp == nil || badResp.Status != http.StatusBadRequest {
		t.Fatalf("bad filter response = %#v", badResp)
	}
	body := decodeBody(t, badResp)
	if body["message"] == "" || body["message"] != body["error"] {
		t.Fatalf("bad filter envelope = %#v", body)
	}
	if !strings.Contains(body["error"].(string), "ghost") {
		t.Fatalf("bad filter message = %v", body["error"])
	}

	cursor, id, cursorResp := docsnippets.CursorExample(2)
	if cursorResp != nil || cursor != "djE6Mg" || id != 2 {
		t.Fatalf("CursorExample(2) = %q %d %#v", cursor, id, cursorResp)
	}
	zeroCursor, _, zeroResp := docsnippets.CursorExample(0)
	if zeroResp == nil || zeroResp.Status != http.StatusBadRequest {
		t.Fatalf("CursorExample(0) = %q %#v", zeroCursor, zeroResp)
	}
	zeroBody := decodeBody(t, zeroResp)
	if zeroBody["error"] != "invalid cursor" {
		t.Fatalf("cursor error body = %#v", zeroBody)
	}

	page := docsnippets.CursorResponse([]docsnippets.Article{{ID: 1, Title: "Halo"}}, "djE6Mg", 2, true)
	data, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	var pageBody map[string]any
	if err := json.Unmarshal(data, &pageBody); err != nil {
		t.Fatal(err)
	}
	if pageBody["next_cursor"] != "djE6Mg" || pageBody["per_page"].(float64) != 2 || pageBody["has_more"] != true {
		t.Fatalf("cursor page json = %s", data)
	}
	if items, ok := pageBody["data"].([]any); !ok || len(items) != 1 {
		t.Fatalf("cursor page data = %#v", pageBody["data"])
	}
}

// Snippet: #impor, #ekspor
func TestIOSnippet(t *testing.T) {
	csvData := "sku,nama,harga\nSKU-001,Kopi Arabika,45000\nSKU-002,Teh Hijau,30000\n"
	rows, err := docsnippets.ParseProductRows(csvData)
	if err != nil {
		t.Fatalf("ParseProductRows: %v", err)
	}
	if len(rows) != 2 || len(rows[0]) != 3 || rows[0][0] != "SKU-001" || rows[1][1] != "Teh Hijau" {
		t.Fatalf("parsed rows = %#v", rows)
	}

	// The published ImportProducts handler uses legacy ParseCSV; document
	// that a sku,nama,harga header is not auto-skipped by that parser.
	legacy, err := panelkit.ParseCSV(csvData)
	if err != nil {
		t.Fatalf("ParseCSV: %v", err)
	}
	if len(legacy) != 3 || legacy[0][0] != "sku" {
		t.Fatalf("legacy ParseCSV rows = %#v", legacy)
	}

	res := docsnippets.ExportProductRows([]docsnippets.Product{
		{ID: 1, SKU: "SKU-001", Name: "Kopi Arabika", PriceCents: 45000},
		{ID: 2, SKU: "SKU-002", Name: "Teh Hijau", PriceCents: 30000},
	})
	if got := res.Header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	mediaType, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	if err != nil || mediaType != "attachment" || params["filename"] != "products.csv" {
		t.Fatalf("Content-Disposition = %q (%v)", res.Header.Get("Content-Disposition"), err)
	}
	rec := serveResponse(t, res, http.MethodGet, "/panelkit/products/export")
	if rec.Code != http.StatusOK {
		t.Fatalf("export status = %d, want 200", rec.Code)
	}
	want := "id,sku,name,price_cents\n1,SKU-001,Kopi Arabika,45000\n2,SKU-002,Teh Hijau,30000\n"
	if got := rec.Body.String(); got != want {
		t.Fatalf("export body = %q, want %q", got, want)
	}
}

// Snippet: #readiness, #codegen, #mulai, #referensi
func TestRuntimeSnippet(t *testing.T) {
	cases := []struct {
		env  string
		want bool
	}{
		{"local", true},
		{"dev", true},
		{"demo", true},
		{"test", false},
		{"production", false},
		{"staging", false},
	}
	for _, tc := range cases {
		cfg := &config.Config{App: config.App{Env: config.Environment(tc.env)}}
		if got := docsnippets.CodegenEnabled(cfg); got != tc.want {
			t.Fatalf("CodegenEnabled(%q) = %v, want %v", tc.env, got, tc.want)
		}
	}
	if docsnippets.CodegenEnabled(nil) {
		t.Fatal("CodegenEnabled(nil) must be false")
	}

	// ReadyRoute must register the handler on a real router.
	route := routing.New()
	docsnippets.ReadyRoute(route, &config.Config{})
	if len(docsnippets.HostMigrations) == 0 {
		t.Fatal("expected host migrations fixture")
	}

	paths := docsnippets.PanelPaths()
	if paths["default_prefix"] != "/panelkit" || paths["meta_path"] != "/meta" {
		t.Fatalf("panel paths = %#v", paths)
	}
	if got := docsnippets.CustomPrefixPackage().Prefix(); got != "/admin" {
		t.Fatalf("custom prefix = %q, want /admin", got)
	}
	if got := docsnippets.QuickstartPackage().Prefix(); got != "/panelkit" {
		t.Fatalf("default package prefix = %q", got)
	}
	if err := docsnippets.QuickstartPackage().Register(nil); err != nil {
		t.Fatalf("Register(nil) on valid package: %v", err)
	}
	if err := panelkit.New(nil).Register(nil); err == nil {
		t.Fatal("Register(nil) must reject nil resource")
	}
	if opts := docsnippets.ApplicationOptions(); len(opts.Packages) != 1 {
		t.Fatalf("options packages = %#v", opts.Packages)
	}
}

// Snippet: #mulai (Package.Register mounting in a Laravel Go app) + #codegen
func TestQuickstartPackageMountsWithLaravel(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":              "local",
			"APP_KEY":              "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"APP_URL":              "http://localhost",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"QUEUE_CONNECTION":     "sync",
			"SESSION_DRIVER":       "memory",
		}),
		Packages: []laravel.Package{docsnippets.QuickstartPackage()},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[docsnippets.AdminUser]{})
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/panelkit/codegen", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != `{"status":"available"}` {
		t.Fatalf("GET /panelkit/codegen = %d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/panelkit/meta", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /panelkit/meta = %d, want 401 (body %q)", rec.Code, rec.Body.String())
	}
}

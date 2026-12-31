package panelkit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type slugModel struct {
	ID    int64  `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type stringIDModel struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type uintModel struct {
	ID       int64  `json:"id"`
	Count    uint   `json:"count"`
	Small    uint8  `json:"small"`
	Medium   uint16 `json:"medium"`
	Large    uint32 `json:"large"`
	Huge     uint64 `json:"huge"`
	Optional *uint8 `json:"optional"`
}

func decodeResponseBody(t *testing.T, res *web.Response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.Body, &body); err != nil {
		t.Fatalf("response body is not JSON: %v (%s)", err, res.Body)
	}
	return body
}

func assertClientError(t *testing.T, res *web.Response, status int) map[string]any {
	t.Helper()
	if res.Status != status {
		t.Fatalf("status = %d, want %d (body: %s)", res.Status, status, res.Body)
	}
	body := decodeResponseBody(t, res)
	message, _ := body["message"].(string)
	legacy, _ := body["error"].(string)
	if message == "" || message != legacy {
		t.Fatalf("message/error envelope = %#v, want equal non-empty strings", body)
	}
	return body
}

func TestMalformedInputReturnsClientErrorEnvelope(t *testing.T) {
	res := validatedArticle(t)

	req := httptest.NewRequest(http.MethodPost, "/panelkit/articles", strings.NewReader("{oops"))
	req.Header.Set("Content-Type", "application/json")
	resp := res.Handlers.Create(web.NewRequest(req))
	assertClientError(t, resp, http.StatusBadRequest)

	bulkRes := NewResource[articleModel]("bulk_articles", "articles").
		AllowCreate("title").
		BulkAction(BulkAction[articleModel]{
			Name: "archive",
			Handle: func(context.Context, []articleModel, map[string]any) (any, error) {
				t.Fatal("handler must not run for malformed input")
				return nil, nil
			},
		}).
		Build()
	if err := bulkRes.Validate(); err != nil {
		t.Fatal(err)
	}
	bulkReq := httptest.NewRequest(http.MethodPost, "/panelkit/bulk_articles/bulk/archive", strings.NewReader("{oops"))
	bulkReq.Header.Set("Content-Type", "application/json")
	bulkReq.SetPathValue("action", "archive")
	bulkResp := bulkRes.DispatchBulkAction(web.NewRequest(bulkReq))
	assertClientError(t, bulkResp, http.StatusBadRequest)
}

func TestInvalidQueryAndCursorUseClientErrorEnvelope(t *testing.T) {
	res := validatedArticle(t)

	badFilter := httptest.NewRequest(http.MethodGet, "/panelkit/articles?filter%5Bghost%5D=1", nil)
	resp := res.Handlers.Index(web.NewRequest(badFilter))
	body := assertClientError(t, resp, http.StatusBadRequest)
	if _, ok := body["errors"]; ok {
		t.Fatalf("400 error must not carry an errors map: %#v", body)
	}
	if !strings.Contains(body["error"].(string), "ghost") {
		t.Fatalf("filter error message = %v", body["error"])
	}

	badCursor := httptest.NewRequest(http.MethodGet, "/panelkit/articles?cursor=not-base64", nil)
	cursorResp := res.Handlers.Index(web.NewRequest(badCursor))
	assertClientError(t, cursorResp, http.StatusBadRequest)

	stringRes := NewResource[slugModel]("slugs", "slugs").
		PrimaryKey("slug").
		AllowCreate("title").
		Build()
	if err := stringRes.Validate(); err != nil {
		t.Fatal(err)
	}
	wrongCursor := httptest.NewRequest(http.MethodGet, "/panelkit/slugs?cursor="+EncodeCursor(7), nil)
	wrongResp := stringRes.Handlers.Index(web.NewRequest(wrongCursor))
	assertClientError(t, wrongResp, http.StatusBadRequest)
}

func TestValidationErrorEnvelopeIncludesErrorsMap(t *testing.T) {
	resp := validationErrorResponse(map[string]string{"title": "this field is required"})
	body := assertClientError(t, resp, http.StatusUnprocessableEntity)
	fields, ok := body["errors"].(map[string]any)
	if !ok || fields["title"] != "this field is required" {
		t.Fatalf("errors = %#v", body["errors"])
	}
}

func TestRecordLookupUsesRouteIDAndDeclaredPrimaryKey(t *testing.T) {
	ctx := db.Unavailable(nil).Context(context.Background())

	articleRes := validatedArticle(t)
	intQuery, err := recordByRouteID[articleModel](articleRes, "42")
	if err != nil {
		t.Fatalf("int lookup: %v", err)
	}
	_, intArgs, err := intQuery.ToSQL(ctx)
	if err != nil {
		t.Fatalf("int ToSQL: %v", err)
	}
	if len(intArgs) != 1 {
		t.Fatalf("int args = %#v", intArgs)
	}
	if got, ok := intArgs[0].(int64); !ok || got != 42 {
		t.Fatalf("int arg = %#v (%T), want int64(42)", intArgs[0], intArgs[0])
	}

	slugRes := NewResource[slugModel]("slugs", "slugs").
		PrimaryKey("slug").
		AllowCreate("title").
		Build()
	if err := slugRes.Validate(); err != nil {
		t.Fatal(err)
	}
	if slugRes.PrimaryKey != "slug" {
		t.Fatalf("primary key = %q", slugRes.PrimaryKey)
	}
	stringQuery, err := recordByRouteID[slugModel](slugRes, "hello-world")
	if err != nil {
		t.Fatalf("string lookup: %v", err)
	}
	stringSQL, stringArgs, err := stringQuery.ToSQL(ctx)
	if err != nil {
		t.Fatalf("string ToSQL: %v", err)
	}
	if !strings.Contains(stringSQL, "slug") || len(stringArgs) != 1 || stringArgs[0] != "hello-world" {
		t.Fatalf("string lookup SQL = %s args = %#v", stringSQL, stringArgs)
	}

	if _, err := recordByRouteID[articleModel](articleRes, "not-an-int"); !db.IsNotFound(err) {
		t.Fatalf("invalid id error = %v, want NotFound", err)
	}
	if _, err := recordByRouteID[articleModel](articleRes, ""); !db.IsNotFound(err) {
		t.Fatalf("empty id error = %v, want NotFound", err)
	}
	if _, err := recordByRouteID[slugModel](slugRes, ""); !db.IsNotFound(err) {
		t.Fatalf("empty string id error = %v, want NotFound", err)
	}

	// Only the {id} route parameter identifies the record. A request with only
	// a parameter named after the primary key must 404 before touching the DB.
	wrongParam := httptest.NewRequest(http.MethodGet, "/panelkit/slugs/hello-world", nil)
	wrongParam.SetPathValue("slug", "hello-world")
	showResp := slugRes.Handlers.Show(web.NewRequest(wrongParam))
	if showResp.Status != http.StatusNotFound {
		t.Fatalf("show status = %d, want 404 (body: %s)", showResp.Status, showResp.Body)
	}
}

func TestCursorHelpersSupportIntAndStringPrimaryKeys(t *testing.T) {
	intRes := validatedArticle(t)
	intKey, err := intRes.cursorKeyValue(EncodeCursor(42))
	if err != nil {
		t.Fatalf("int cursor: %v", err)
	}
	if got, ok := intKey.(int64); !ok || got != 42 {
		t.Fatalf("int cursor key = %#v", intKey)
	}
	rowKey, ok := intRes.rowKeyValue(&articleModel{ID: 9})
	if !ok {
		t.Fatal("missing int row key")
	}
	if encoded := encodeCursorValue(rowKey); encoded != EncodeCursor(9) {
		t.Fatalf("encoded int cursor = %q", encoded)
	}
	if decoded, err := DecodeCursorValue(EncodeCursor(42)); err != nil {
		t.Fatalf("legacy v1 decode: %v", err)
	} else if decoded != int64(42) {
		t.Fatalf("legacy v1 cursor = %#v", decoded)
	}

	stringRes := NewResource[slugModel]("slugs", "slugs").
		PrimaryKey("slug").
		AllowCreate("title").
		Build()
	if err := stringRes.Validate(); err != nil {
		t.Fatal(err)
	}
	if !stringRes.pkIsString() {
		t.Fatal("slug primary key should be detected as string")
	}
	stringKey, err := stringRes.cursorKeyValue(EncodeStringCursor("abc-1"))
	if err != nil || stringKey != "abc-1" {
		t.Fatalf("string cursor key = %#v, err = %v", stringKey, err)
	}
	if _, err := stringRes.cursorKeyValue(EncodeCursor(5)); err == nil {
		t.Fatal("numeric cursor must be rejected for a string primary key")
	}
	stringRow, ok := stringRes.rowKeyValue(&slugModel{Slug: "abc-2"})
	if !ok {
		t.Fatal("missing string row key")
	}
	if encoded := encodeCursorValue(stringRow); encoded != EncodeStringCursor("abc-2") {
		t.Fatalf("encoded string cursor = %q", encoded)
	}
	if decoded, err := DecodeCursorValue(EncodeStringCursor("abc-2")); err != nil || decoded != "abc-2" {
		t.Fatalf("string cursor decode = %#v, err = %v", decoded, err)
	}

	idStringRes := NewResource[stringIDModel]("tokens", "tokens").
		AllowCreate("title").
		Build()
	if err := idStringRes.Validate(); err != nil {
		t.Fatal(err)
	}
	if idStringRes.PrimaryKey != "id" || !idStringRes.pkIsString() {
		t.Fatalf("string id primary key = %q, isString = %v", idStringRes.PrimaryKey, idStringRes.pkIsString())
	}
	idKey, err := idStringRes.cursorKeyValue(EncodeStringCursor("tok-1"))
	if err != nil || idKey != "tok-1" {
		t.Fatalf("string id cursor key = %#v, err = %v", idKey, err)
	}
}

func TestUintConversionAndErrors(t *testing.T) {
	modelType := reflect.TypeOf(uintModel{})
	cases := []struct {
		column string
		raw    any
		want   any
	}{
		{"count", "42", uint(42)},
		{"small", json.Number("255"), uint8(255)},
		{"medium", float64(12), uint16(12)},
		{"large", int64(7), uint32(7)},
		{"huge", "18446744073709551615", uint64(^uint64(0))},
		{"optional", "9", uint8(9)},
		{"optional", "", (*uint8)(nil)},
	}
	for _, tc := range cases {
		got, err := convertValue(modelType, tc.column, tc.raw)
		if err != nil {
			t.Fatalf("%s(%#v): %v", tc.column, tc.raw, err)
		}
		if tc.column == "optional" && tc.want == (*uint8)(nil) {
			if ptr, ok := got.(*uint8); !ok || ptr != nil {
				t.Fatalf("%s(%#v) = %#v, want nil *uint8", tc.column, tc.raw, got)
			}
			continue
		}
		if tc.column == "optional" {
			ptr, ok := got.(*uint8)
			if !ok || ptr == nil || *ptr != tc.want.(uint8) {
				t.Fatalf("%s(%#v) = %#v, want %v", tc.column, tc.raw, got, tc.want)
			}
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s(%#v) = %#v (%T), want %#v", tc.column, tc.raw, got, got, tc.want)
		}
	}

	errorCases := []struct {
		column string
		raw    any
		want   string
	}{
		{"small", "-1", "negative"},
		{"small", json.Number("-1"), "negative"},
		{"small", int64(-5), "negative"},
		{"small", 256, "overflows"},
		{"small", "300", "overflows"},
		{"small", 1.5, "whole number"},
		{"medium", float64(70000), "overflows"},
		{"count", "-3", "negative"},
		{"huge", "18446744073709551616", "overflows"},
	}
	for _, tc := range errorCases {
		if _, err := convertValue(modelType, tc.column, tc.raw); err == nil {
			t.Fatalf("%s(%#v): expected error", tc.column, tc.raw)
		} else if !strings.Contains(strings.ToLower(err.Error()), tc.want) {
			t.Fatalf("%s(%#v) error = %q, want substring %q", tc.column, tc.raw, err, tc.want)
		}
	}

	target := reflect.New(modelType).Elem()
	if err := setModelField(target, "small", json.Number("128")); err != nil {
		t.Fatalf("setModelField: %v", err)
	}
	if got := target.FieldByName("Small").Interface().(uint8); got != 128 {
		t.Fatalf("Small = %d, want 128", got)
	}
	if err := setModelField(target, "small", "-1"); err == nil {
		t.Fatal("expected negative uint rejection in setModelField")
	}
	if got := target.FieldByName("Small").Interface().(uint8); got != 128 {
		t.Fatalf("Small changed after failed set: %d", got)
	}
}

func TestLikeAndSearchEscapeWildcards(t *testing.T) {
	ctx := db.Unavailable(nil).Context(context.Background())
	res := validatedArticle(t)
	input := `50%_\x`

	filtered, err := applyFilters(model.Query[articleModel](), res, []FilterValue{
		{Field: "title", Op: OpLike, Value: input},
	})
	if err != nil {
		t.Fatalf("applyFilters: %v", err)
	}
	filterSQL, filterArgs, err := filtered.ToSQL(ctx)
	if err != nil {
		t.Fatalf("filter ToSQL: %v", err)
	}
	if !strings.Contains(strings.ToLower(filterSQL), "escape ?") {
		t.Fatalf("filter SQL lacks ESCAPE clause: %s", filterSQL)
	}
	if len(filterArgs) != 2 || filterArgs[0] != `%50\%\_\\x%` || filterArgs[1] != `\` {
		t.Fatalf("filter args = %#v", filterArgs)
	}

	searched := applySearch(model.Query[articleModel](), res, input)
	searchSQL, searchArgs, err := searched.ToSQL(ctx)
	if err != nil {
		t.Fatalf("search ToSQL: %v", err)
	}
	if strings.Count(strings.ToLower(searchSQL), "escape ?") != 2 {
		t.Fatalf("search SQL should escape both fields: %s", searchSQL)
	}
	if len(searchArgs) != 4 || searchArgs[0] != `%50\%\_\\x%` || searchArgs[1] != `\` ||
		searchArgs[2] != `%50\%\_\\x%` || searchArgs[3] != `\` {
		t.Fatalf("search args = %#v", searchArgs)
	}

	singleRes := NewResource[articleModel]("articles", "articles").
		Searchable("title").
		Build()
	if err := singleRes.Validate(); err != nil {
		t.Fatal(err)
	}
	singleSQL, singleArgs, err := applySearch(model.Query[articleModel](), singleRes, input).ToSQL(ctx)
	if err != nil {
		t.Fatalf("single search ToSQL: %v", err)
	}
	if !strings.Contains(strings.ToLower(singleSQL), "escape ?") ||
		len(singleArgs) != 2 || singleArgs[0] != `%50\%\_\\x%` {
		t.Fatalf("single search SQL = %s args = %#v", singleSQL, singleArgs)
	}
}

func TestMaxListRowsBuilderAndLimit(t *testing.T) {
	base := NewResource[articleModel]("articles", "articles").
		AllowCreate("title")
	capped := base.MaxListRows(2)
	if base.res.MaxListRows != 0 {
		t.Fatalf("base MaxListRows mutated to %d", base.res.MaxListRows)
	}
	res := capped.Build()
	if res.MaxListRows != 2 {
		t.Fatalf("MaxListRows = %d, want 2", res.MaxListRows)
	}
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}

	ctx := db.Unavailable(nil).Context(context.Background())
	limitedSQL, _, err := applyListRowLimit(model.Query[articleModel](), res).ToSQL(ctx)
	if err != nil {
		t.Fatalf("limited ToSQL: %v", err)
	}
	if !strings.Contains(strings.ToLower(limitedSQL), "limit 2") {
		t.Fatalf("limited SQL = %s", limitedSQL)
	}

	unlimitedSQL, _, err := applyListRowLimit(model.Query[articleModel](), base.Build()).ToSQL(ctx)
	if err != nil {
		t.Fatalf("unlimited ToSQL: %v", err)
	}
	if strings.Contains(strings.ToLower(unlimitedSQL), "limit") {
		t.Fatalf("default list must remain unlimited: %s", unlimitedSQL)
	}
}

type cacheRaceModel struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

func TestModelFieldCacheConcurrentAccess(t *testing.T) {
	typ := reflect.TypeOf(cacheRaceModel{})
	const workers = 32
	const iterations = 50

	var wg sync.WaitGroup
	errs := make(chan string, workers*iterations)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				fields := deriveFields(typ)
				if len(fields) != 3 {
					errs <- "unexpected derived field count"
					return
				}
				if _, ok := modelFieldByJSON(typ, "name"); !ok {
					errs <- "modelFieldByJSON missed name"
					return
				}
				if _, ok := modelFieldByJSON(typ, "ghost"); ok {
					errs <- "modelFieldByJSON found ghost"
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}

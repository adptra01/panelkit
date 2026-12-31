package panelkit

import (
	"errors"
	"iter"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"
)

func serveCSVT(t *testing.T, res *web.Response) *httptest.ResponseRecorder {
	t.Helper()
	kernel := &web.Kernel{Handler: func(*web.Request) *web.Response { return res }}
	rec := httptest.NewRecorder()
	kernel.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/export", nil))
	return rec
}

func rowsFrom(values ...[]string) iter.Seq2[[]string, error] {
	return func(yield func([]string, error) bool) {
		for _, row := range values {
			if !yield(row, nil) {
				return
			}
		}
	}
}

func TestExportCSVHeaderRowsAndContentType(t *testing.T) {
	res := ExportCSV[[]string]("report.csv", []string{"id", "name"},
		rowsFrom([]string{"1", "Alice"}, []string{"2", "Bob"}))
	if got := res.Header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	mediaType, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	if err != nil {
		t.Fatalf("Content-Disposition = %q: %v", res.Header.Get("Content-Disposition"), err)
	}
	if mediaType != "attachment" || params["filename"] != "report.csv" {
		t.Fatalf("Content-Disposition = %q", res.Header.Get("Content-Disposition"))
	}

	rec := serveCSVT(t, res)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	want := "id,name\n1,Alice\n2,Bob\n"
	if got := rec.Body.String(); got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestExportCSVSanitizesFilename(t *testing.T) {
	cases := []string{
		`evil";\r\nX-Injected: 1.csv`,
		"evil\"\r\nX-Injected: 1.csv",
		"dir\\file.csv",
		"a;b.csv",
		"laporan á.csv",
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			res := ExportCSV[[]string](name, nil, rowsFrom([]string{"ok"}))
			disposition := res.Header.Get("Content-Disposition")
			if strings.ContainsAny(disposition, "\r\n") {
				t.Fatalf("CRLF in Content-Disposition: %q", disposition)
			}
			mediaType, params, err := mime.ParseMediaType(disposition)
			if err != nil {
				t.Fatalf("invalid Content-Disposition %q: %v", disposition, err)
			}
			if mediaType != "attachment" || params["filename"] == "" {
				t.Fatalf("unexpected filename parameter in %q", disposition)
			}
			rec := serveCSVT(t, res)
			if rec.Header().Get("X-Injected") != "" {
				t.Fatal("header injection succeeded")
			}
			if got := rec.Body.String(); got != "ok\n" {
				t.Fatalf("body = %q, want %q", got, "ok\n")
			}
		})
	}
}

func TestExportCSVIteratorErrorAbortsStream(t *testing.T) {
	sentinel := errors.New("iterator failed")
	rows := func(yield func([]string, error) bool) {
		if !yield([]string{"1", "Alice"}, nil) {
			return
		}
		if !yield(nil, sentinel) {
			return
		}
		yield([]string{"2", "Bob"}, nil)
	}

	res := ExportCSV[[]string]("report.csv", []string{"id", "name"}, rows)

	rec := httptest.NewRecorder()
	kernel := &web.Kernel{Handler: func(*web.Request) *web.Response { return res }}
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		kernel.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/export", nil))
	}()
	if recovered != http.ErrAbortHandler {
		t.Fatalf("recovered = %v, want http.ErrAbortHandler", recovered)
	}
	// web.Kernel discards its buffered writer after aborting, so the client
	// receives a truncated response rather than a complete CSV.
	if got := res.Header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}

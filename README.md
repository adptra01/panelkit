# panelkit

**Documentation site:** <https://adptra01.github.io/panelkit/>

`panelkit` is a small, server-driven admin panel and CRUD runtime for
[Laravel for Go](https://go.laravel.com) applications. It gives any host
application a Filament-like resource layer:

- immutable, chainable resource builder with fail-fast startup validation;
- explicit create/update allowlists (mass-assignment safe by default);
- relation declarations with typo diagnostics that list valid alternatives;
- policy hooks for authentication and authorization;
- allowlisted JSON CRUD handlers with correct `404`/`405` behavior;
- opt-in soft deletes (`SoftDelete()`/`SoftDeleteColumn()`) for nullable
  `*time.Time` columns, hiding trashed rows and turning `DELETE` into a
  timestamp update;
- per-row savepoint CSV import and constant-memory streaming CSV export;
- a database-and-migration readiness handler (`503` while behind);
- environment-gated scaffolding routes that disappear outside local/dev/demo.

The package is deliberately domain-neutral. It knows about resources, fields,
relations, policies and tables — never about the host's industry.

## Install

```go
import "github.com/adptra01/panelkit"
```

For local development against an unreleased copy, use a local `go.work`
workspace (see below). Released host modules consume the public module from
the Go proxy without a `replace` directive.

## Quick start

```go
type Article struct {
    ID         int64  `json:"id"`
    Title      string `json:"title"`
    AuthorID   int64  `json:"author_id"`
}

func resources() []*panelkit.Resource {
    return []*panelkit.Resource{
        panelkit.NewResource[Article]("articles", "articles").
            BelongsTo("author", "authors").
            AllowCreate("title", "author_id").
            AllowUpdate("title").
            Searchable("title").
            WithPolicy(myPolicy).
            Build(),
    }
}

func package_() *panelkit.Package {
    return panelkit.New(resources()...) // mount prefix defaults to /panelkit
}
```

Register the package in the Laravel application options:

```go
laravel.Options{
    Packages: []laravel.Package{package_()},
}
```

The host can choose its own mount prefix:

```go
&panelkit.Package{Resources: resources(), RoutePrefix: "/admin"}
```

## Reference fixtures

Two neutral example consumers live under `examples/`:

- `examples/blog` — authors, categories and posts;
- `examples/commerce` — products, orders, order lines and invoices.

Every core API must stay convincing in both fixtures. If a proposed feature
only makes sense for one specific industry, it belongs in that host, not here.

## Development

```bash
./scripts/check-domain-leak.sh
go vet ./...
go test -race ./...
```

### Konsumsi lokal via `go.work` (development)

Untuk pengembangan berdampingan terhadap versi belum dirilis, host aplikasi
bisa membuat `go.work` di root proyek yang berisi panelkit dan dependensi lain.

```go
go 1.27.5

use (
    ./panelkit
    ./laravel-go-app
)
```

Catatan: `go.work` **bukan** di-commit ke repositori utama. Aplikasi yang
dipublikasikan melalui proxy Go hanya perlu:

```go
go get github.com/adptra01/panelkit
```

di `go.mod` tanpa direktif `replace`. Path modul di `go.work` bisa berbeda-
beda dengan host; sekadar membutuhkan modul panelkit yang sedang dikembangkan.

### Modul publik tanpa `replace`

`go.mod` aplikasi hanya perlu impor modul publik:

```go
go get github.com/adptra01/panelkit
```

Tidak ada `replace github.com/adptra01/panelkit => ./panelkit` di
`go.mod` publik. Gunakan `go.work` hanya untuk development lokal.

### Tentang versi v0.2.0

v0.2.0 adalah increment di cabang master yang belum ditag atau dirilis publik;
situs ini mendokumentasikan perilaku master. Badge versi tetap `v0.1.1` atau
diubah menjadi `master / v0.2.0-dev` secara konsisten. Jangan sebarang klaim
"baru diterbitkan".

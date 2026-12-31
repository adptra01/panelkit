# 06 — Adaptasi Referensi Filament & Blueprint ke Panelkit, Laragen, dan UI Kit

Dokumen ini menggali **kemungkinan adaptasi** dari pola Filament dan Laravel
Blueprint ke stack aktual:

```
Filament/Blueprint (referensi produk & DX)
        │
        ▼
Panelkit (runtime Go + kontrak JSON + aturan server)
        │
        ├── Laragen (YAML → Go, migrasi, request, metadata, halaman tipis)
        └── UI kit React/Inertia (renderer schema, bukan sumber kebenaran)
```

Acuan teknis utama adalah dokumentasi `go.laravel.com v0.7.0` yang terpasang
di module cache, bukan asumsi API PHP/Laravel. Filament/Blueprint dipakai
sebagai referensi konsep, bukan untuk disalin API-nya 1:1.

> Status: dokumen eksplorasi. Beberapa simbol yang dibahas sebagai target
> mungkin sedang muncul di working tree (mis. `MaxListRows`,
> `ParseCSVWithOptions`, helper cursor string). Implementasi final tetap
> mengikuti hasil verifikasi `go test -race`, review, dan gate domain.

---

## 1. Prinsip adaptasi

1. **Server tetap sumber kebenaran.** UI boleh menyembunyikan tombol, tetapi
   setiap endpoint tetap menjalankan policy, allowlist kolom, validasi, dan
   proteksi field.
2. **Schema adalah kontrak, bukan eksekusi UI.** Panelkit memancarkan
   deskriptor JSON; React/Inertia dan template HTMX adalah renderer.
3. **Jangan meniru Livewire/Blade/PHP resource class.** Padankan dengan
   builder Go, generator YAML, dan komponen React.
4. **Panelkit domain-netral.** Istilah dan aturan khusus aplikasi konsumen
   tetap di host. Contoh dokumentasi memakai blog, commerce, atau konten
   umum.
5. **Setiap adaptasi harus punya bukti.** Primitive baru perlu tes unit,
   contoh `examples/blog` atau `examples/commerce`, dan idealnya HTTP/DB
   harness.
6. **Gunakan primitive framework sebelum membuat mekanisme paralel.**
   Paginator, relasi, validasi, search, notifikasi, policy, dan testing
   sudah disediakan `go.laravel.com`.
7. **Kompatibilitas diutamakan.** Penambahan field JSON/builder bersifat
   minor; perubahan bentuk respons atau nama query harus dicatat sebagai
   perubahan kontrak.

---

## 2. Kapabilitas framework yang bisa langsung diadaptasi

### 2.1 Pagination

Dokumentasi framework menyediakan tiga mode:

- `Paginate` — paginator bernomor dengan query count dan link.
- `SimplePaginate` — prev/next tanpa count, cocok untuk tabel besar.
- `CursorPaginate` — keyset cursor untuk feed/infinite scroll.
- `r.Page(defaultSize)` dan `r.PageNamed(name, size)` membaca parameter
  `page`/cursor.
- `Paginator.Appends(url.Values{...})` mempertahankan query filter/sort.
- Inertia `inertia.Scroll(...)` mendukung infinite scroll.

**Adaptasi panelkit:**

- Jangan mempertahankan hanya mode array dan cursor kustom. Tambahkan
  `PaginationMode` atau opsi resource:
  - `array` — perilaku lama, dengan peringatan/unlimited default;
  - `numbered` — `Paginate`;
  - `simple` — `SimplePaginate`;
  - `cursor` — `CursorPaginate` atau cursor panelkit yang sudah ada.
- Parameter publik tetap `page`, `per_page`, `sort`, `direction`, dan
  `filter[field][op]`.
- Respons numbered harus memakai bentuk paginator framework agar UI kit bisa
  memakai `links`, `current_page`, `last_page`, `total`, `from`, `to`.
- Cursor panelkit boleh tetap dipakai untuk kompatibilitas, tetapi jangka
  panjang adaptasikan `pagination.CursorPaginator` jika bentuknya stabil.

**Dampak:** `query.go`, `handlers.go`, `schema.go`, `docs/plan/05`,
`DataTable.tsx`, generator handler.

---

### 2.2 Relasi model

Framework mendukung:

- `BelongsTo`, `HasOne`, `HasMany`, `BelongsToMany`;
- eager loading `With`, `WithWhere`, `WithCount`;
- filter relasi `WhereRelation`, `WhereRelationEq`, `HasWhere`,
  `WhereBelongsTo`;
- `model.Related` dan `model.Load`/`LoadWhere`;
- aggregate count/sum/min/max/avg.

**Adaptasi panelkit:**

Saat ini `Relation` hanya deskripsi `{name,target}` dan validasi nama.
Naikkan menjadi kontrak relasi yang cukup untuk UI tanpa mengekspos query
bebas:

```json
{
  "name": "author",
  "type": "belongs_to",
  "resource": "authors",
  "foreign_key": "author_id",
  "owner_key": "id",
  "display_field": "name",
  "multiple": false,
  "searchable": true,
  "options_endpoint": "/panelkit/authors/options"
}
```

Endpoint bertahap:

1. `GET /{resource}/options?field={relation}&q=&page=` — daftar ringan
   `{value,label}` untuk select.
2. `GET /{resource}/{id}/relations/{relation}` — daftar relasi untuk
   relation manager.
3. `POST /{resource}/{id}/relations/{relation}` — attach/associate jika
   policy mengizinkan.
4. `DELETE /{resource}/{id}/relations/{relation}/{relatedId}` — detach.

**Aturan keamanan:**

- Nama relasi harus ada di allowlist `Resource.Relations`.
- Resource target harus terdaftar dan lolos policy `viewAny`/`view`.
- Field label harus allowlist; jangan memakai kolom sensitif.
- Filter/pencarian options memakai query builder panelkit yang sudah
   di-allowlist.
- Jangan izinkan klien mengirim nama method/relasi arbitrary.

**Laragen:** generate FK, index, model relation tag, request rule, options
handler, dan metadata relasi dari YAML.

---

### 2.3 Validasi dan Precognition

Framework menyediakan struct request dengan `Rules()`, `rule.Required`,
`rule.Email`, `rule.In`, `rule.Max`, `rule.Min`, `model.Unique`, transform
tag, dan Precognition. Respons validasi Inertia memakai prop `errors`.

Panelkit saat ini punya validasi deklaratif sendiri untuk schema dinamis.
Posisi yang tepat bukan mengganti framework, tetapi **menjembatani**:

- Validasi schema panelkit tetap menjadi lapisan generik untuk JSON API.
- Host boleh memasang `Validator`/`ValidateInput` hook yang memakai
  `r.Validate[T]()` atau aturan framework yang lebih kaya.
- Laragen menghasilkan request struct + `Rules()` untuk resource yang
  dibuat generator; panelkit dapat memanggil hook tersebut jika disediakan.
- Metadata form tetap mengirim aturan ringan (`required`, `min`, `max`,
  `pattern`, `options`) untuk UX langsung; validasi server tetap final.

**Precognition:**

- Jangka menengah, sediakan endpoint/handler validasi field yang meneruskan
  header `Precognition-Validate-Only` ke validator host.
- Untuk mode schema-only tanpa struct host, validasi deklaratif panelkit bisa
  mengembalikan 422 yang sama; jangan mengklaim Precognition penuh sebelum
  header dan sentinel framework teruji.

---

### 2.4 Otorisasi dan ability UI

Framework punya `auth.Authenticate`, policy, `auth.Allow/Deny`, dan pola
membagikan ability ke Inertia. Filament menyembunyikan aksi berdasarkan
policy, tetapi keamanan tetap di server.

**Adaptasi:**

Tambahkan `abilities` ke `ResourceSchema`:

```json
{
  "abilities": {
    "view_any": true,
    "view": true,
    "create": false,
    "update": true,
    "delete": false,
    "publish": true,
    "archive": false
  }
}
```

Sumber ability:

- policy resource untuk aksi standar;
- definisi action untuk aksi kustom;
- optional `AbilityFunc(ctx, action, resource)` yang lebih kaya daripada
  `Policy func(... ) error`.

Untuk tombol per baris, ability bergantung pada record. Jangan memuat semua
record ke memori hanya untuk otorisasi. Pilihan:

1. serializer hook `Can(ctx, action, item) bool` yang dipanggil saat
   membentuk JSON;
2. endpoint ability batch `POST /{resource}/abilities` dengan daftar id;
3. UI hanya menyembunyikan aksi global; server tetap menolak per record.

Opsi 1 paling sederhana untuk skala kecil; opsi 2 lebih baik untuk tabel
besar.

---

### 2.5 Search

Framework punya package `search` dengan engine database, Meilisearch,
Typesense, dan Turbopuffer; model memakai search tags, `SearchIndexed`,
`search.Query`, serta paginasi.

Panelkit saat ini memakai `LIKE` pada `SearchFields`. Adaptasi bertahap:

1. **Default:** `LIKE` aman dengan escape wildcard (PK-513).
2. **SearchProvider interface:**

   ```go
   type SearchProvider interface {
       Search(ctx context.Context, res *Resource, q string, page Page) (any, error)
   }
   ```

   Sediakan `LikeSearchProvider` default.
3. **Framework search adapter:** host yang sudah mengaktifkan
   `search.Query[Model]()` dapat memasang provider per resource.
4. **Global search:** `GET /search?q=` mengembalikan grup hasil per resource
   yang lolos `viewAny`, dengan batas per resource dan total.

Kontrak global search:

```json
{
  "query": "wireless",
  "results": [
    {
      "resource": "products",
      "label": "Wireless Keyboard",
      "description": "SKU-1001",
      "url": "/panelkit/products/12"
    }
  ]
}
```

UI `CommandPalette` dapat memakai endpoint ini; jika endpoint belum ada,
palette hanya navigasi resource.

---

### 2.6 Notifikasi dan feedback aksi

Framework punya `notification.Send`, channel mail/SMS/Slack, queueing, dan
`notificationtest`. Filament memakai notifikasi toast untuk hasil aksi.

Panelkit tidak boleh memiliki channel notifikasi sendiri. Cukup tetapkan
**amplop hasil aksi**:

```json
{
  "ok": true,
  "result": {"id": 12, "status": "published"},
  "notification": {
    "title": "Post published",
    "body": "The record is now visible.",
    "tone": "success"
  },
  "redirect": "/panelkit/posts/12"
}
```

UI `ActionRunner` membaca `notification` dan menampilkannya sebagai toast;
jika tidak ada, UI memakai pesan default. Untuk notifikasi asinkron
(laporan impor/ekspor selesai), host memakai package notification framework
dan panelkit hanya menyediakan kontrak descriptor di `/meta/widgets` atau
endpoint notifikasi host.

---

### 2.7 Mounting web vs API

Framework membedakan:

- route `web`: session, CSRF, Inertia;
- route `api`: stateless, JSON, token opsional, CORS `/api`;
- route `Bare`: tanpa middleware bawaan, untuk webhook.

Panelkit saat ini mount lewat `app.Web` dengan `auth.Authenticate` di dalam
group. Itu tepat untuk admin browser, tetapi kurang ideal untuk klien
terpisah.

**Target konfigurasi Package:**

```go
panelkit.Package{
    Resources: resources,
    RoutePrefix: "/panelkit",
    Mount: panelkit.MountWeb, // default
}
```

Mode:

- `MountWeb` — session + CSRF + Inertia-compatible;
- `MountAPI` — group API framework, token auth, JSON error;
- `MountBare` — host memasang middleware sendiri; panelkit hanya
  mengembalikan handler/routes.

Jangan melemahkan CSRF pada mode web. Jika host ingin pengecualian,
dokumentasikan `route.Without(middleware.ValidateCSRFToken{})` secara
spesifik untuk prefix API, bukan seluruh panel admin.

---

### 2.8 Inertia dan UI kit

Framework Inertia menyediakan:

- `inertia.Render` / `RenderPage`;
- `Defer`, `Lazy`, `Optional`;
- `Scroll`;
- flash data;
- form errors;
- polling;
- live props via broadcast.

Ada dua cara integrasi:

1. **JSON-first (saat ini):** React memakai `fetch` ke endpoint panelkit.
   Cocok untuk panel terpisah, API, dan contoh package.
2. **Inertia adapter:** subpackage opsional, mis. `panelkitinertia`, yang
   memasang controller tipis dan membagikan `PanelSchema` + paginator
   sebagai props. Halaman React tetap memakai komponen resource yang sama.

Jangan memaksa panelkit core mengimpor Inertia jika tidak perlu; adapter
terpisah menjaga core tetap ringan dan dapat dipakai lewat JSON.

---

### 2.9 Testing dan database

Framework menyediakan `laraveltest.New`, `RefreshDatabase`, HTTP JSON test
client, `AssertStatus`, dan database test copy PostgreSQL/SQLite in-memory.

Ini menjawab PK-530:

- Buat `paneltest` harness atau test di `panelkittest` yang menerima
  `laraveltest.Option`/DB URL.
- CI panelkit menambah service PostgreSQL; unit murni tetap jalan tanpa DB.
- Test lifecycle:
  - meta dan navigasi terfilter policy;
  - list/sort/filter/pagination/cursor;
  - create 201 + 422 field errors;
  - show/update/destroy 200/404/403;
  - row/bulk action;
  - CSV import/export;
  - CSRF pada mode web;
  - token auth pada mode API.

---

## 3. Adaptasi area Filament secara bertahap

### 3.1 Panel, navigasi, dan halaman resource

Sudah ada: `PanelSchema`, `NavGroup`, `NavItem`, label, grup, ikon, urutan,
`/meta`, `/meta/{resource}`.

Tambahan yang bernilai:

- `schema_version` untuk kompatibilitas klien;
- `abilities` global;
- `record_title` / `title_field` untuk breadcrumb dan global search;
- `pages` descriptor: index/create/edit/show/relation/widget;
- `navigation_badge` sebagai fungsi host, bukan query otomatis;
- breadcrumb dan page header di UI kit;
- dukungan multi-panel: beberapa `Package` dengan prefix dan policy berbeda.

**Jangan** membuat panelkit mengetahui nama peran khusus aplikasi. Cukup
policy/ability.

---

### 3.2 Tabel

Sudah ada: kolom, badge, sort dasar, filter dasar, selection UI, column
toggle UI, mobile cards, pagination prev/next.

Adaptasi berikutnya berdasarkan Filament:

1. Paginator framework + numbered page links.
2. Default sort dan multi-sort terbatas (maksimal 2–3 kolom).
3. Filter lanjutan:
   - date range;
   - number range;
   - relation select;
   - boolean tri-state;
   - filter query string yang dapat dibagikan.
4. `per_page` options dan batas maksimum server.
5. Column visibility persistence di `localStorage` (preferensi klien, bukan
   data keamanan).
6. Summary row/aggregate memakai `WithCount`/aggregate framework.
7. Reorder rows hanya jika resource punya kolom urut dan endpoint aksi
   khusus; jangan pakai update massal arbitrary.
8. Polling opsional di UI, dengan jeda dan hanya saat tab aktif.

Semua filter/sort harus melewati allowlist server. State UI bukan sumber
kebenaran.

---

### 3.3 Form

Sudah ada: `FormField`, component registry dasar, validasi klien, error
server, select/checkbox/date/number/textarea.

Adaptasi berikutnya:

- Field layout: section, grid columns, tabs, collapsible group.
- Field state: disabled/read-only/hidden berdasarkan ability atau data.
- Relation select dengan endpoint options.
- Enum/options dengan warna dan label (Laragen sedang dikerjakan).
- File/image upload memakai filesystem framework; simpan path/URL, bukan
  base64 di database.
- Repeaters/key-value untuk JSON column, tetapi hanya jika skema kolom
  JSON divalidasi ketat.
- Dependent fields: endpoint options atau schema `depends_on`; hindari
  mengeksekusi logika host di klien.
- Precognition untuk validasi field.
- Wizard/multi-step form sebagai komponen UI, dengan satu endpoint submit.

Aturan penting: aturan `required`, `max`, `pattern`, dan `options` di schema
hanya untuk UX; server tetap memvalidasi.

---

### 3.4 Actions

Sudah ada: row action, bulk action, konfirmasi, action runner UI, envelope
`sukses/result`.

Adaptasi berikutnya:

- Header action dan action pada halaman Show/Edit.
- Modal action dengan form field sendiri.
- Action visibility berbasis ability/record.
- Action transaction: opsi `Transactional bool` yang membungkus `Handle`
  dalam `db.Transaction`.
- Action event/audit hook.
- Bulk-all dengan filter yang sama, bukan hanya ID di halaman aktif.
- Respons `notification` dan `redirect`.
- Konfirmasi berbahaya dengan ketik nama/konfirmasi jika diperlukan host.

Action handler tetap milik host; panelkit hanya load, authorize, decode
input, menjalankan, dan membungkus respons.

---

### 3.5 Infolist/detail

Sudah ada `Infolist` dan `SchemaDetail` dasar.

Tambahan:

- entry types: text, badge, bool, date, image, link, copyable, list,
  key-value;
- grid/section/tab layout;
- relation tabs;
- action header;
- empty state;
- sanitasi konten: React sudah escape secara default; jangan memakai
  `dangerouslySetInnerHTML` untuk data host.

---

### 3.6 Relation manager

Ini kesenjangan besar Filament dan bernilai tinggi.

Urutan implementasi yang aman:

1. Schema relasi dan validasi graph.
2. Options endpoint untuk form select.
3. Read-only relation list di Show page.
4. Create related dengan parent ID yang dipaksa server.
5. Associate/attach untuk many-to-many.
6. Dissociate/detach dengan policy.
7. Relation table memakai `DataTable` yang sama.

Laragen perlu menghasilkan FK dan model relation lebih dulu atau bersamaan.

---

### 3.7 Widget dan dashboard

Filament widget umumnya: stats, chart, table, dan custom widget. Panelkit
tidak boleh menghitung metrik domain. Pola yang tepat:

```go
type Widget struct {
    Name   string
    Label  string
    Kind   string // stat, chart, table, custom
    Layout WidgetLayout
    Load   func(ctx context.Context) (any, error)
    Can    func(ctx context.Context) bool
}
```

Endpoint:

- `GET /meta/widgets` — deskriptor widget yang diizinkan;
- `GET /widgets/{name}` — data widget.

UI menyediakan `WidgetGrid`, `StatCard`, `ChartCard` (chart library dipilih
host; panelkit tidak memaksa dependency), dan `TableWidget`.

---

### 3.8 Notifikasi dan global search

Untuk notifikasi in-app, ada dua lapis:

1. **Action feedback** — langsung dari respons aksi.
2. **Persistent notifications** — host memiliki model/tabel notifikasi;
   panelkit hanya menyediakan resource atau endpoint read-only generik.

Global search memakai `SearchProvider`; command palette UI sudah punya
kerangka, tetapi endpoint belum ada.

---

### 3.9 Import/export lanjutan

CSV dasar sudah ada. Untuk data besar:

- Export berjalan sebagai job queue, bukan request HTTP panjang.
- Import memakai upload file → job → laporan baris gagal → notifikasi.
- Simpan file di filesystem framework, bukan memory.
- Batasi ukuran upload dan timeout route.
- Sediakan template CSV dan endpoint template.
- Pertahankan endpoint sinkron untuk dataset kecil.

---

## 4. Adaptasi Blueprint ke Laragen

Blueprint kuat pada definisi kolom, modifier, index, foreign key, relasi,
dan statement controller. Laragen tidak perlu meniru sintaks YAML/PHP
Blueprint; yang diadaptasi adalah **cakupan fitur dan jaminan generator**.

### 4.1 Skema YAML v2 yang disarankan

```yaml
resource: Article
table: articles
label: Article
plural: Articles
group: Content
icon: file-text
navigation_sort: 10

model:
  route_key: slug
  soft_delete: false

fields:
  - name: title
    type: string
    length: 160
    required: true
    searchable: true
    table:
      sortable: true
      toggleable: true
    form:
      component: text
      col_span: 2
      placeholder: Article title

  - name: state
    type: enum
    required: true
    default: draft
    options:
      - value: draft
        label: Draft
        color: gray
      - value: published
        label: Published
        color: green

  - name: author_id
    type: foreign_id
    relation: author
    constrained: true
    on_delete: restrict

relations:
  - name: author
    type: belongs_to
    resource: Author
    foreign_key: author_id
    display_field: name

table:
  default_sort: created_at
  default_direction: desc
  per_page: 25
  columns: [title, state, author_id, created_at]

filters:
  - field: state
    kind: select
  - field: created_at
    kind: date_range

form:
  layout: grid
  columns: 2

actions:
  - name: publish
    kind: row
    confirm: Publish this article?
  - name: archive
    kind: bulk

policy:
  model: ArticlePolicy
  abilities: [viewAny, view, create, update, delete, publish, archive]
```

### 4.2 Pemetaan modifier Blueprint

| Konsep Blueprint | Target Laragen |
|---|---|
| `string`, `text`, `integer`, `boolean`, `timestamp` | Type map `spec.Types` |
| `date`, `decimal`, `json`, `uuid`, `longText` | LG-212 setelah cek method schema |
| `nullable`, `default`, `unique` | Field spec + migrasi + request rules |
| `index`, `unique` | `table.Index` / `table.Unique` |
| `foreignId + constrained + cascadeOnDelete` | FK + index + model relation |
| `timestamps`, `softDeletes` | timestamp dan soft delete |
| relasi controller statement | handler/resource action, bukan controller PHP |
| seeder/factory | factory Go + seeder idempoten |

### 4.3 Arsitektur generator yang diinginkan

1. **Parse** — YAML v1/v2 dengan `KnownFields(true)` untuk typo.
2. **Normalize** — nama, tipe, default, label, relasi.
3. **Validate graph** — target relasi, FK, display field, duplikasi route.
4. **Plan** — daftar file Overwrite vs CreateIfMissing dan migrasi.
5. **Render** — model, migrasi, factory, request, handler, routes, policy,
   metadata, TS types, halaman React tipis.
6. **Verify** — `go/parser`, `go build`, `tsc`, golden test.
7. **Sync** — tulis atomik; file developer-owned tidak ditimpa.
8. **Manifest** — `.laragen/manifest.json` untuk melacak output tanpa
   auto-delete.

### 4.4 Prioritas Laragen berikutnya

- LG-210/211: metadata format/min/max/default + enum/options.
- LG-220/224: default sort, whitelist sort, filter, parameter panelkit.
- LG-230/233: graph relasi, FK, index, eager load, options.
- LG-240/243: action, bulk, policy ability, navigasi.
- LG-200/204: catalog dan compile-check output.
- LG-260/261: versi migrasi/manifest.
- LG-270: CLI validate/dry-run/diff.
- LG-282: introspeksi schema DB menjadi YAML.

---

## 5. Kontrak tambahan yang disarankan untuk schema v1.1

### 5.1 ResourceSchema

Tambahan backward-compatible:

```json
{
  "schema_version": "1.1",
  "record_title": "title",
  "abilities": {
    "view_any": true,
    "create": true,
    "update": true,
    "delete": false
  },
  "pagination": {
    "mode": "numbered",
    "default_per_page": 25,
    "per_page_options": [10, 25, 50, 100],
    "max_per_page": 100
  },
  "default_sort": {"field": "created_at", "direction": "desc"},
  "relations": [],
  "header_actions": [],
  "layout": {"form_columns": 2}
}
```

### 5.2 Options endpoint

`GET /{resource}/options?field=author_id&q=ali&page=1`

```json
{
  "data": [
    {"value": "1", "label": "Alice"},
    {"value": "2", "label": "Ali"}
  ],
  "next_page_url": "/panelkit/authors/options?page=2"
}
```

### 5.3 Relation endpoint

`GET /posts/12/relations/comments?sort=created_at&direction=desc`

```json
{
  "relation": "comments",
  "parent": {"value": "12", "label": "Post title"},
  "data": [],
  "meta": {"total": 0, "per_page": 25}
}
```

### 5.4 Action result

```json
{
  "ok": true,
  "result": {},
  "notification": {"title": "Saved", "tone": "success"},
  "redirect": "/panelkit/posts/12"
}
```

---

## 6. Backlog adaptasi bernomor

| ID | Area | Pekerjaan | Dependensi |
|---|---|---|---|
| `AD-101` | Pagination | Adapter `Paginate/SimplePaginate/CursorPaginate`, opsi per-page, respons konsisten | PK-504 selesai |
| `AD-102` | Query | Samakan operator dan bentuk filter dengan kontrak; uji escape LIKE | PK-513 |
| `AD-103` | Auth | Ability map di `/meta`; ability per record atau batch | Policy hook |
| `AD-104` | Validasi | Hook validator host + bridge `r.Validate`; metadata aturan | — |
| `AD-105` | Relasi | Schema relasi v2 + endpoint options | AD-103 |
| `AD-106` | Relasi | Read-only relation manager endpoint + UI | AD-105, AD-101 |
| `AD-107` | Search | `SearchProvider`, default LIKE, adapter framework search, global endpoint | PK-513 |
| `AD-108` | Actions | Amplop notification/redirect, transaksi opsional, modal action | Action schema |
| `AD-109` | Async IO | Import/export queue + notifikasi + laporan | Queue/notification host |
| `AD-110` | Mount | Mode web/api/bare + dokumentasi CSRF/token | — |
| `AD-111` | Inertia | Subpackage adapter opsional dan props schema | Kontrak v1.1 |
| `AD-112` | Widget | Widget descriptor + data endpoint + UI grid | AD-103 |
| `AD-113` | Notifikasi | Kontrak notification center read-only | Host notification model |
| `AD-114` | Upload | Field file/image, signed URL/path, validasi MIME/ukuran | Filesystem host |
| `AD-115` | Testing | HTTP+PostgreSQL harness dan CI service | PK-530 |
| `AD-201` | Laragen | YAML v2 parser + graph validation | Kontrak v1.1 |
| `AD-202` | Laragen | Enum/options/metadata form/table | LG-211 |
| `AD-203` | Laragen | Relasi, FK, index, eager load, options handler | AD-105 |
| `AD-204` | Laragen | Pagination/sort/filter generated handler | AD-101/102 |
| `AD-205` | Laragen | Action, bulk, policy ability, navigation | AD-103/108 |
| `AD-206` | Laragen | Manifest, dry-run/diff, trace DB → YAML | Schema inspector |
| `AD-301` | UI | Data source adapter JSON vs Inertia props | AD-111 |
| `AD-302` | UI | Relation select/manager | AD-105/106 |
| `AD-303` | UI | Command palette global search | AD-107 |
| `AD-304` | UI | Widget grid/stat/chart/table | AD-112 |
| `AD-305` | UI | Toast/notification center | AD-108/113 |
| `AD-306` | UI | Upload field dan image preview | AD-114 |
| `AD-307` | UI | Vitest + Testing Library dengan fixture schema | UI-490 |
| `AD-401` | Wrapper | Petakan dan dokumentasikan seam panelkit ↔ `go.laravel.com`; pisahkan tipe schema murni dari tipe HTTP/framework | — |
| `AD-402` | Wrapper | Adapter paginator framework → kontrak tabel panelkit/UI | AD-101 |
| `AD-403` | Wrapper | Transaction/action runner dan loader record generik | PK-504 |
| `AD-404` | Wrapper | Route registrar mode web/api/bare + CSRF/token | AD-110 |
| `AD-405` | Wrapper | Renderer Inertia opsional untuk schema/resource pages | AD-111 |
| `AD-406` | Laragen | Mode output `native` vs `panelkit`: descriptor resource tipis + halaman Inertia, bukan duplikasi CRUD | AD-201 |
| `AD-407` | Wrapper | Tes kompatibilitas seam terhadap `go.laravel.com v0.7.0` dan upgrade check | AD-115 |

---

## 7. Urutan eksekusi yang disarankan

### Gelombang 0 — Stabilisasi increment berjalan

1. Selesaikan PK-CORE dan review.
2. Gabungkan PK-IO yang sudah lulus review.
3. Perbaiki DOCS-V2 sampai lulus review.
4. Selesaikan review LG-V2 dan perbaiki temuan.
5. Jalankan gate panelkit + app, commit/push terpisah.

### Gelombang 1 — Kontrak v1.1 dan pagination

1. `AD-101` pagination framework.
2. `AD-103` abilities di meta.
3. `AD-108` action envelope.
4. `AD-102` query hardening.
5. UI memakai paginator/ability/action notification.

### Gelombang 2 — Relasi dan form kaya

1. `AD-105` options endpoint.
2. `AD-203` Laragen relation/FK.
3. `AD-106` relation manager.
4. Layout form dan field lanjutan.
5. `AD-104` validation bridge/Precognition.

### Gelombang 3 — Search, widget, notifikasi, IO async

1. `AD-107` global search.
2. `AD-112` widgets.
3. `AD-113` notification center.
4. `AD-109` queued import/export.
5. `AD-114` upload.

### Gelombang 4 — Generator dan ekosistem

1. `AD-201` YAML v2 graph.
2. `AD-204/205` query/action/policy/nav generation.
3. `AD-206` manifest/diff/trace.
4. `AD-110/111` API mode dan Inertia adapter.
5. `AD-115` PostgreSQL CI dan harness.

---

## 8. Risiko dan batasan

- **Jangan membuat query builder klien.** Klien hanya mengirim parameter
  yang sudah ditentukan; server yang menerjemahkan ke query.
- **Jangan mengekspos relasi tanpa policy.** Relasi adalah permukaan data
  baru dan harus diperlakukan seperti resource baru.
- **Sensitive output tetap tanggung jawab host.** Panelkit dapat memblokir
  penulisan dan menyembunyikan field dari schema, tetapi serialisasi model
  tetap harus memakai `json:"-"` atau DTO untuk data sensitif.
- **API mode bukan sekadar prefix.** Auth, CSRF, CORS, error JSON, dan
  throttling harus dikonfigurasi eksplisit.
- **Generator tidak boleh menimpa file developer.** Hooks, policy, dan
  kode kustom memakai mode create-if-missing atau blok ekstensi.
- **Chart/upload/queue tidak boleh menambah dependency berat ke core.**
  Letakkan adapter di subpackage atau biarkan host memilih library.
- **Dokumentasi harus mengikuti kode.** Fitur yang belum ada diberi label
  target/roadmap, bukan contoh seolah sudah rilis.

---

## 9. Kandidat implementasi berikutnya dengan nilai tertinggi

Jika hanya lima hal yang dikerjakan setelah stabilisasi saat ini:

1. **Paginator framework + UI numbered pagination** — langsung meningkatkan
   kesiapan tabel produksi.
2. **Abilities di `/meta` dan tombol aksi UI** — menyamakan pengalaman
   Filament tanpa melemahkan keamanan.
3. **`/options` relasi + relation select** — membuka jalan relation manager
   dan generator FK.
4. **Validation bridge/Precognition** — mengurangi duplikasi aturan antara
   schema panelkit dan request framework.
5. **Laragen enum + sort/filter metadata** — membuat generator langsung
   menghasilkan UI yang hidup, bukan hanya CRUD dasar.

Kelima item ini memiliki dependensi rendah terhadap fitur eksperimental dan
dapat diverifikasi dengan unit test, golden test, serta build frontend.

---

## 10. Adaptasi wrapper Go ↔ `go.laravel.com`

Pertanyaan tentang "wrapper kode dari Go ke Laravel" perlu dipisahkan menjadi
tiga hal yang berbeda.

### 10.1 Bukan wrapper PHP Laravel

Tidak ada runtime PHP, Eloquent, Artisan, atau Blade di proyek ini.
`go.laravel.com` adalah framework Go yang terinspirasi Laravel. Jadi tidak
ada transpiler atau wrapper yang menjalankan kode PHP/Filament/Blueprint di
Go. Filament dan Blueprint hanya sumber referensi pola:

- resource/table/form/action → schema Go + React renderer;
- Blueprint modifiers → tipe schema/migrasi Laragen;
- controller statements → handler Go yang idiomatik.

### 10.2 Panelkit sudah menjadi wrapper tipis di atas framework Go

Panelkit saat ini sudah membungkus sebagian primitive `go.laravel.com`:

| Primitive framework | Pemakaian panelkit | Bentuk wrapper yang diinginkan |
|---|---|---|
| `web.Request`, `web.Response`, `web.JSON`, `web.Fail` | Handler CRUD, aksi, meta, CSV stream | Tetap langsung dipakai; jangan buat response framework generik baru |
| `model.Query[T]`, `model.FromRoute` | List, lookup, bulk action | Loader/query applier yang teruji, bukan ORM abstraction |
| `db.Transaction` | `ImportRows` | Action runner opsional dengan transaksi |
| `auth.Authenticate` | Group route panelkit | Route registrar dengan mode web/api/bare |
| `routing.Router` | `Package.Register` | Konfigurasi mount dan middleware eksplisit |
| `web.Stream` | `ExportCSV` | Sudah tipis dan sesuai |
| `pagination.Paginator` | Belum dipakai di list panelkit | Adapter `AD-101/AD-402` |
| `search.Query` | Belum dipakai | `SearchProvider` adapter `AD-107` |
| `notification.Send` | Belum dipakai | Hanya kontrak notifikasi aksi/async, bukan wrapper channel |
| `inertia.Render` | Belum dipakai panelkit core | Subpackage adapter opsional `AD-111/AD-405` |

Aturan wrapper:

1. **Bungkus hanya bagian yang punya alasan arsitektur**: kontrak schema,
   allowlist, keamanan, kompatibilitas, dan pengujian.
2. **Jangan buat ulang ORM, router, validator, atau paginator.** Jika
   primitive framework sudah baik, pakai langsung.
3. **Jangan sembunyikan tipe framework dari kode host.** Handler yang
   dihasilkan Laragen boleh dan sebaiknya tetap memakai `*web.Request`,
   `model.Query`, `r.Validate`, dan `inertia.Render`.
4. **Schema descriptor harus tetap netral.** Tipe JSON/metadata tidak boleh
   membawa tipe privat framework.
5. **Setiap wrapper harus punya tes kontrak.** Saat versi
   `go.laravel.com` naik, tes ini mendeteksi perubahan signature/perilaku.

### 10.3 Dua mode output Laragen

Saat ini Laragen menghasilkan CRUD native yang berdiri sendiri:

- model, migrasi, factory;
- request struct + `Rules()`;
- `crud_gen.go` dengan `model.Query`, paginator, Inertia;
- policy, routes, dan halaman React tipis.

Di sisi lain, panelkit resource dideklarasikan manual di aplikasi host.
Untuk resource admin standar, ini berpotensi duplikasi logika. Adaptasi
wrapper yang berguna adalah memberi Laragen dua mode:

#### Mode `native` (default saat ini)

Laragen menghasilkan handler idiomatik `go.laravel.com` secara penuh. Cocok
untuk resource dengan banyak aturan khusus, alur transaksi kompleks, atau
halaman kustom.

#### Mode `panelkit` (target `AD-406`)

Laragen menghasilkan:

1. model, migrasi, factory, request/policy seperti sekarang;
2. **satu file descriptor resource**, mis.
   `handlers/<resource>/panel_resource_gen.go`, yang memanggil
   `panelkit.NewResource[Model](...)` dengan columns/form/filters/actions;
3. halaman Inertia tipis yang memakai komponen `resources/js/components/resource`;
4. route panelkit atau route Inertia adapter, bukan CRUD ganda untuk path
   yang sama.

Dengan mode ini, wrapper bukan menggantikan framework, tetapi menyatukan
**generator**, **schema runtime**, dan **UI kit**:

```text
YAML ──► Laragen ──► Go model/migration/request/policy
                  └─► panelkit Resource descriptor
                  └─► React page tipis + schema types

HTTP ──► panelkit handler ──► model/db/auth framework
     └─► Inertia adapter (opsional) ──► React resource pages
```

### 10.4 Batas yang tidak boleh dilewati

- Jangan membuat wrapper PHP-to-Go atau menjanjikan kompatibilitas plugin
  Filament/Blueprint.
- Jangan membuat panelkit bergantung pada kode aplikasi konsumen.
- Jangan membungkus semua API framework hanya untuk "gaya Laravel"; wrapper
  harus mengurangi duplikasi atau mengamankan kontrak.
- Jangan mendaftarkan route native dan panelkit pada method+path yang sama
  untuk satu resource. Pilih satu pemilik route per resource, atau bedakan
  prefix (mis. `/resources/posts` untuk Inertia native dan `/panelkit/posts`
  untuk JSON admin).
- Jangan menganggap wrapper sebagai lapisan keamanan; policy, validasi, dan
  proteksi kolom tetap harus berjalan di server.

### 10.5 Definisi selesai untuk lapisan wrapper

- Ada peta dependensi langsung panelkit ke package `go.laravel.com`.
- Interface seam hanya dibuat untuk bagian yang benar-benar perlu
  substitusi/testing: paginasi, search, notifikasi, transaksi, renderer.
- Mode `native` tetap bekerja tanpa panelkit runtime.
- Mode `panelkit` menghasilkan descriptor yang tervalidasi dan halaman
  tipis yang lolos `tsc` + build.
- Tes kontrak menjalankan lifecycle HTTP/DB minimal dengan PostgreSQL.
- Dokumentasi menjelaskan kapan host memakai mode native versus panelkit.

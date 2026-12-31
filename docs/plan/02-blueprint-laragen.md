# 02 — Paritas Laravel Blueprint & Task Laragen

Sumber: riset dokumentasi Laravel Blueprint (`blueprint.laravelshift.com`)
Desember 2026, audit `internal/spec` + `internal/gen` + template + golden,
dan audit UI kit. Laragen adalah generator YAML → kode idiomatik Laravel Go
di repo aplikasi konsumen (`laravel-go-app`), **bukan** bagian modul panelkit.
Dokumen ini tetap disimpan di panelkit karena menjadi acuan kontrak bersama.

---

## A. Inventaris fitur Blueprint (target konsep)

### A1. Draft & perintah

- [ ] `LG-001` Satu file draft berisi `models`, `controllers`, `seeders` (Laragen: satu resource per file YAML + direktori `examples/`; pertahankan).
- [ ] `LG-002` Perintah `build` (Laragen: `sync`).
- [ ] `LG-003` Perintah `erase` berbasis manifest/cache `.blueprint` (Laragen: belum; `LG-180`).
- [ ] `LG-004` Perintah `new` membuat draft awal (Laragen: belum; `LG-170`).
- [ ] `LG-005` Perintah `trace` introspeksi skema DB → draft (Laragen: belum; `LG-181`).
- [ ] `LG-006` Perintah `stubs` untuk kustomisasi template (Laragen: template di-embed; belum ada perintah publish).
- [ ] `LG-007` Konfigurasi path/namespace/generator (Laragen: flag `-root`; konfigurasi file belum).

### A2. Tipe kolom

Blueprint mendukung seluruh tipe migrasi Laravel. Target Laragen:

- [x] `string`, `text`, `integer/bigInteger`, `boolean`, `timestamp/datetime`.
- [ ] `LG-110` `date`, `time`, `decimal(precision,scale)`, `float/double`.
- [ ] `LG-111` `json/jsonb`, `uuid`, `enum(values...)`.
- [ ] `LG-112` `longText/mediumText`, `char`, `binary`.
- [ ] `LG-113` `foreignId`/`foreignIdFor`/`foreignUuid`.
- [ ] `LG-114` Argumen tipe inline gaya Blueprint (`string:400`, `decimal:8,2`, `enum:a,b,c`) **sebagai alternatif** bentuk map yang sudah ada.

### A3. Modifier kolom

- [x] `nullable`, `unique`, `default`.
- [ ] `LG-120` `index` (index biasa), `primary`.
- [ ] `LG-121` `unsigned`, `autoIncrement`.
- [ ] `LG-122` `foreign` + `onDelete`/`onUpdate` (`cascade|restrict|set null|no action`).
- [ ] `LG-123` `comment`, `charset/collation`.
- [ ] `LG-124` `useCurrent`/`useCurrentOnUpdate` untuk timestamp.
- [ ] `LG-125` `length` eksplisit terpisah dari aturan validasi `max`.

### A4. Index & key

- [ ] `LG-130` Index komposit: `indexes: [{columns:[a,b], unique:true}]`.
- [ ] `LG-131` Index unik komposit.
- [ ] `LG-132` Urutan migrasi berdasarkan dependensi FK (topological sort), bukan alfabet tabel.
- [ ] `LG-133` Migrasi pivot untuk `belongsToMany` (dibuat setelah tabel induk).

### A5. Relasi

Blueprint: `belongsTo`, `hasOne`, `hasMany`, `belongsToMany`, `morphTo`,
`morphOne`, `morphMany`, `morphToMany`, `hasManyThrough`, `hasOneThrough`.

- [ ] `LG-140` `belongsTo` dari kolom `*_id` + FK.
- [ ] `LG-141` `hasMany` / `hasOne`.
- [ ] `LG-142` `belongsToMany` + tabel pivot.
- [ ] `LG-143` Alias relasi (`hasMany: Comment:reply`).
- [ ] `LG-144` Pivot model kustom (`belongsToMany: Team:&Membership`).
- [ ] `LG-145` Relasi morph/through (setelah dasar stabil; verifikasi dukungan framework).
- [ ] `LG-146` Validasi graph lintas-file: target model ada, FK ada, display field ada, tidak ada siklus yang tidak didukung.

### A6. Controller & statements

Blueprint statements: `validate`, `save`, `store`, `update`, `find`, `query`
(`where`, `order`, `limit`), `render`, `respond`, `redirect`, `flash`,
`delete`, `dispatch`, `fire`, `notify`, `send`.

- [x] Resource shorthand 7 aksi web (Laragen selalu generate 7 aksi).
- [ ] `LG-150` Subset aksi: `resource: all|web|api|index,show|api.store,...`.
- [ ] `LG-151` Aksi kustom deklaratif `set_fields` (mis. publish → status/timestamp).
- [ ] `LG-152` Aksi kustom `hook` (fungsi developer di `hooks.go`, tidak ditimpa).
- [ ] `LG-153` Query statement: filter/sort/limit default yang di-generate.
- [ ] `LG-154` `respond`/API resource mode (JSON transformer) di samping Inertia/HTMX.
- [ ] `LG-155` Invokable single-action controller.

### A7. Validasi, factory, seeder, tes

- [x] Aturan turunan: required, max/min, email, datetime, unique (+ ignore update).
- [ ] `LG-160` Aturan `in`, `exists` (FK), `regex`, `url`, `confirmed`, `between`.
- [ ] `LG-161` Pesan validasi kustom.
- [ ] `LG-162` Factory states.
- [ ] `LG-163` Seeder per resource + count + pemakaian state; wiring ke `seeders.All` didokumentasikan (jangan edit file seeder host otomatis).
- [ ] `LG-164` Tes fitur untuk search/filter/sort/aksi/relasi/otorisasi (sekarang hanya CRUD dasar + satu POST kosong).
- [ ] `LG-165` Perbaiki kontradiksi fixture: field `author_email` diisi `"Created Comment"` tetapi request punya aturan email.

### A8. Output view & UI

Blueprint menghasilkan Blade; Laragen menghasilkan Inertia React tipis +
HTMX. Target Filament-like:

- [x] 4 halaman Inertia tipis (Index/Create/Edit/Show) memakai UI kit.
- [x] 4 view HTMX + partial fields.
- [ ] `LG-190` Generator **mem-publish UI kit** `components/resource/*` dengan mode create-if-missing (sekarang kit hanya ada manual di app).
- [ ] `LG-191` Tipe TypeScript spesifik resource (`<Model>Record/Form/Props`).
- [ ] `LG-192` Metadata form/table/filter/action dikirim sebagai props (selaras kontrak `05`).
- [ ] `LG-193` Halaman dashboard/widget.

---

## B. Kondisi Laragen saat ini (fakta audit)

Kekuatan:

- Spec ketat `KnownFields(true)`, naming variants lengkap, validasi dasar.
- Pipeline `LoadFiles → Render → Write` atomik; golden byte-for-byte + flag `-update` + deteksi stale.
- Safe regeneration: `*_gen.go`/registry/TSX ditimpa; `hooks.go` + `policies/<snake>.go` create-if-missing.
- Template Inertia sudah memakai `useForm`, error per field, paginator framework.

Kesenjangan utama:

1. Tidak ada relasi/FK/index/tipe kaya/enum.
2. Filter hanya `q`; sorting selalu `Latest("id")`; paginasi fixed 15.
3. Form/table schema implisit (semua field); tanpa options/badge/relasi.
4. Tidak ada custom/bulk action.
5. Policy hanya `auth.Allow(user != nil)`; tanpa ownership/role/ability aksi.
6. UI kit tidak ikut di-generate; tipe TS generik.
7. Golden tidak meng-compile output; ada bug fixture email.
8. Registry route/migrasi ditulis dari subset input (bisa menyusut saat sync satu file).
9. `table_name` lolos sebagai field dan berpotensi bentrok method `TableName()`.

---

## C. Tasking U0–U18 (urutan kerja yang disarankan)

### Milestone L0 — Kebersihan & kebenaran generator

- [ ] `LG-200` **U0 catalog test:** kunci path output + mode `Overwrite/CreateIfMissing` dalam `internal/gen/catalog_test.go`.
- [ ] `LG-201` **U1** perbaiki primary-field heuristic + fixture email (`LG-165`).
- [ ] `LG-202` **U2** reserved Go/model names (`table_name`, `id`, `created_at`, `updated_at`, `TableName`, `ModelName`).
- [ ] `LG-203` **U15a** perbaiki header file developer-owned (`hooks.go`, `policy.go`): jangan label `DO NOT EDIT`; sesuaikan tes header.
- [ ] `LG-204` Tambah compile-check output golden: `go/parser` untuk sintaks; CI menjalankan `laragen sync` ke app lalu `go build ./... && npm run types:check`.

### Milestone L1 — Metadata & tipe kaya (tanpa relasi)

- [ ] `LG-210` **U3** ekspos `format/min/max/default` ke `FieldMeta`; UI pakai `format==='email'`, min/max, maxlength.
- [ ] `LG-211` **U4** tipe `enum` + `options` (value/label/color): spec, validasi, factory, rule `in`, `FieldMeta`, `<select>`, golden baru.
- [ ] `LG-212` **U1** perluas type map: `date`, `decimal`, `json`, `uuid`, `longtext` (verifikasi method schema di docs framework).
- [ ] `LG-213` **U5** skema presentasi `form`/`table` parse-only (placeholder, help, col_span, visible, align, badge, sortable) tanpa mengubah golden.
- [ ] `LG-214` **U6** render konfigurasi form ke metadata + UI kit + HTMX fields.
- [ ] `LG-215` **U7** render konfigurasi tabel (visibility, align, badge, urutan) di Go metadata, UI kit, dan builder HTML HTMX.

### Milestone L2 — Query: sort, filter, paginasi

- [ ] `LG-220` **U8** `sort/default_sort/direction` + whitelist kolom; ganti `Latest("id")`; header tabel klik-sort.
- [ ] `LG-221` **U9** filter deklaratif tahap 1: select/enum/boolean/number; struct filter + klausa where + metadata + `ResourceFilterBar`.
- [ ] `LG-222` Filter rentang tanggal/angka (tahap 2).
- [ ] `LG-223` Paginasi `per_page` dapat dikonfigurasi + selector; render `links` bernomor.
- [ ] `LG-224` Samakan parameter dengan panelkit (`sort`, `filter[field][op]`) agar satu UI kit bisa memakan dua sumber (Inertia props vs JSON `/meta`).

### Milestone L3 — Relasi & FK

- [ ] `LG-230` **U10** skema `relations`/`field.relation` + `ValidateGraph(resources)` (target, FK, display field).
- [ ] `LG-231` **U11** migrasi FK + index; model relasi sesuai tag framework (verifikasi `database-and-models` skill); factory FK valid.
- [ ] `LG-232` Topological sort migrasi + pivot.
- [ ] `LG-233` **U12** eager load, options relasi, `ResourceForm` relation select, kolom label relasi, feature test dengan parent.
- [ ] `LG-234` Relation manager (lihat `PK-320`–`PK-327`).

### Milestone L4 — Aksi, policy, navigasi

- [ ] `LG-240` **U13** custom action: skema, route, `actions_gen.go`, behavior `set_fields` vs `hook`, konfirmasi UI.
- [ ] `LG-241` **U14** bulk action + `Bulk<Model>Request{IDs}` + route + checkbox UI.
- [ ] `LG-242` **U15b** policy ownership/role + ability aksi kustom + `deleteAny`; tes guest/non-owner/403.
- [ ] `LG-243` **Nav** generate `navigation_gen.go` dan/atau `resources/js/navigation/laragen_gen.ts` (group/label/icon/sort/hidden).

### Milestone L5 — Ekosistem generator

- [ ] `LG-250` **U16a** publish UI kit sebagai template create-if-missing.
- [ ] `LG-251` **U16b** generate tipe TS resource.
- [ ] `LG-260` **U17** versi migrasi per resource + dependency; alter migration berbasis snapshot/diff.
- [ ] `LG-261` **U17c** manifest `.laragen/manifest.json` + peringatan subset registry + `prune` (tidak auto-delete).
- [ ] `LG-270` **U18** CLI `validate`, `-dry-run`, `-diff`; refactor pemindaian direktori.
- [ ] `LG-280` **Widget** YAML `widgets` + provider stub + dashboard.
- [ ] `LG-281` **Seeder/factory states** (`LG-162/163`).
- [ ] `LG-282` **U181** `trace` introspeksi DB → YAML (jangka panjang).

---

## D. Prinsip kompatibilitas YAML v2

1. Semua kunci v1 (`resource`, `table` string, `ui`, `auth`, `fields[]`) tetap
   valid; output golden v1 tidak berubah kecuali PR yang sengaja.
2. `table` boleh string (v1) atau mapping `{name, columns, filters, ...}` (v2)
   melalui custom unmarshal.
3. Kunci baru bersifat opsional; default mereproduksi perilaku sekarang.
4. Parsing tetap `KnownFields(true)`; sediakan namespace `x-*` untuk eksperimen.
5. Relasi divalidasi pada tahap *link* setelah semua file terbaca, bukan saat
   decode per file.
6. Setiap aturan/tipe baru hanya dipancarkan setelah diverifikasi terhadap
   docs `go.laravel.com@v0.7.0`.

Contoh kanonis minimal v2 (blog):

```yaml
version: 2
resource: Post
table:
  name: posts
  default_sort: { column: created_at, direction: desc }
  columns:
    - { field: title, sortable: true }
    - { field: status, format: badge, badge_map: { draft: gray, published: green } }
    - { field: author, relation: author.name }
  filters:
    - { name: status, type: select, options: [{ value: draft, label: Draft }] }
    - { name: author_id, type: relation, relation: authors, label_field: name }
  bulk_actions:
    - { name: publish, ability: update }
    - { name: delete, action: delete, ability: deleteAny, danger: true }

fields:
  - { name: title, type: string, length: 160, searchable: true, rules: [required, "min:3"] }
  - { name: status, type: enum, values: [draft, published, archived], default: draft, widget: select }
  - { name: author_id, type: bigint, references: authors, foreign: { on_delete: cascade }, widget: relation }

relations:
  - { name: author, type: belongsTo, model: Author, foreign_key: author_id, eager: true }

form:
  sections:
    - title: Konten
      columns: 2
      fields:
        - { field: title, span: 2 }
        - { field: body, span: 2, widget: textarea, rows: 6 }

navigation: { group: Blog, icon: file-text, sort: 30 }
policy:
  abilities: [viewAny, view, create, update, delete, deleteAny]
```

Skema lengkap beranotasi (semua kunci) dan contoh blog/commerce ada pada
catatan riset; implementasi parser mengikuti task `LG-210`–`LG-243` dengan
kontrak JSON bersama di [`05-schema-contract.md`](./05-schema-contract.md).

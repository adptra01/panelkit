# 03 — Backlog & Temuan Audit Panelkit

Sumber: audit menyeluruh kode panelkit pada tag v0.1.1 (10 file Go inti,
~1.700 baris), diverifikasi baris per baris. Status diperbarui terhadap
increment `master` berikutnya (schema/query/action layer).

Legenda: `[x]` selesai di working tree (belum tentu dirilis), `[~]` sebagian,
`[ ]` belum.

---

## A. Kebenaran & keamanan (prioritas tertinggi)

- [x] `PK-501` **Allowlist eksplisit menembus field Protected.** Pada v0.1.1
  `writable()` mengembalikan allowlist apa adanya sehingga `ReadOnly`,
  `Sensitive`, dan PK tetap bisa ditulis bila namanya masuk allowlist.
  **Selesai:** `writable()` selalu memfilter kolom protected; ada tes
  `TestWritableAlwaysBlocksProtectedColumns`.
- [x] `PK-502` **Cache field model tanpa sinkronisasi.** `modelFieldCache`
  global ditulis tanpa mutex. **Selesai:** `sync.RWMutex`; aman untuk `-race`.
- [x] `PK-503` **Nama resource tanpa validasi slug.** Nama dipakai langsung
  sebagai segmen route. **Selesai:** pola `^[a-z][a-z0-9_-]*$` + nama
  reservasi `meta`/`codegen`; tes `TestResourceNameValidation`.
- [x] `PK-504` **Primary key kustom/rusak di HTTP.** Validasi mengizinkan PK
  non-`id` (int64/string), tetapi route selalu `{id}` dan
  `model.FromRoute(r, res.PrimaryKey)` memakai argumen sebagai **nama param
  route**; untuk PK bukan `id`, `PathValue("<pk>")` kosong → Show/Update/
  Destroy 404. Cursor juga hardcode kolom `id` dan hanya int64.
  - Opsi A: baca param `id` lalu query `WhereEq(res.PrimaryKey, id)` (atau
    helper framework yang tepat) untuk Show/Update/Destroy.
  - Opsi B: batalkan dukungan PK non-int64 di `Validate` sampai selesai.
  - Cursor generik: abstraksi encode/decode nilai PK (int64/string).
- [ ] `PK-505` **Strategi mounting JSON vs web + CSRF.** Package memakai
  `Registrar.Web` sehingga stack session + `ValidateCSRFToken` aktif. Klien
  API/CLI tanpa cookie/CSRF akan 401/403. Sediakan opsi mount ke group API
  framework atau dokumentasikan cara menambahkan pengecualian CSRF untuk
  prefix JSON. Jangan melemahkan CSRF untuk route web.
- [x] `PK-506` **Body JSON malformed → 500.** `requestInput` mengembalikan
  error yang dilempar ke `web.Fail`. Bedakan error klien (400) vs server.
- [x] `PK-507` **Envelope error tidak seragam.** Error manual memakai
  `{"error":...}` (+ sekarang `errors` untuk 422); error `web.Fail` memakai
  negosiasi framework `{"message":...}` atau HTML. Dokumentasikan dan
  sediakan helper `clientError(status, msg, fields)`.
- [x] `PK-508` **`ExportCSV[T]` punya tipe parameter tak terpakai.** Hapus `T`
  atau manfaatkan untuk derivasi kolom; escape `filename` di
  `Content-Disposition` (kutip/CRLF). Perbaiki contoh situs yang wajib
  `ExportCSV[Product](...)`.
- [x] `PK-509` **Deteksi header CSV terlalu sempit.** `ParseCSV` hanya
  mengenali sel pertama `code`/`kode`; header `id,sku,name,...` tidak
  di-skip sehingga header masuk sebagai baris data. Tambahkan
  `ParseOptions{Header bool}` / `ParseCSVWithHeader` tanpa memutus
  `ParseCSV` lama; deteksi heuristik yang lebih umum sebagai opsi.
- [x] `PK-510` **`Sensitive` tanpa builder & tanpa redaksi respons.** Builder
  `Sensitive(names...)` sudah ditambahkan di increment ini untuk proteksi
  tulis; redaksi output tetap tanggung jawab host (`json:"-"` atau DTO).
  Dokumentasikan batas ini dengan jujur.
- [x] `PK-511` **`SoftDelete` adalah field mati.** Sudah diimplementasikan:
  builder immutable `SoftDelete()`/`SoftDeleteColumn()`, validasi model
  `*time.Time`, scope `IS NULL` pada list/show/update/destroy, DELETE menulis
  timestamp, kolom soft-delete read-only & tidak writable, capability
  `soft_delete` di schema. Mode `trashed`/restore belum disediakan.
- [x] `PK-512` **Konversi `uint*` belum didukung** (setelah `float*`
  ditambahkan). Tambahkan case atau batasi tipe yang didukung di docs.
- [x] `PK-513` **LIKE wildcard tidak di-escape.** `q` dan filter `like`
  membungkus `%...%` tanpa escape `%`/`_`/`\`. Escape dengan klausa ESCAPE
  yang didukung framework.
- [x] `PK-514` **List default tanpa LIMIT.** Mode array biasa mengembalikan
  semua baris. Dokumentasikan peringatan + sediakan batas keras opsional
  (mis. `max_list_rows`) atau dorong paginasi.
- [x] `PK-515` **`failed: null` pada impor sukses.** `RowError` slice nil
  di-serialize `null`; inisialisasi `[]RowError{}` untuk envelope `[]`.
- [x] `PK-516` **Nama resource bentrok dengan resource framework/route
  lain.** Selain `meta`/`codegen`, pertimbangkan reservasi `actions`,
  `bulk`, `options`, `search`, `relations` bila route tersebut ditambahkan.

---

## B. Tes & bukti integrasi

- [x] `PK-530` **Harness HTTP+DB.** Ditambahkan harness PostgreSQL nyata
  (`panelkittest` + `http_db_test.go`) dengan skip bersih tanpa
  `PANELKIT_DATABASE_URL`/`DATABASE_URL`, plus service PostgreSQL di CI.
  Mencakup list/sort/filter/cursor/max_rows, CRUD + 404/422, policy 403,
  auth/CSRF web stack, row/bulk action, dan `/meta`.
- [x] `PK-531` Tes `ImportRows` (commit/savepoint, nomor baris, kegagalan
  transaksi luar), `ExportCSV` (header/baris/error iterator), `Readiness`
  (DB + tabel migrasi), `CodegenEnabled` matrix, `Package.Register`
  (`app=nil`, route terpasang).
- [x] `PK-532` Perbaiki dua tes contoh yang salah nama:
  `examples/blog/blog_test.go` `TestBlogRejectsTypoRelation` dan
  `examples/commerce/commerce_test.go` sejenisnya saat ini hanya memvalidasi
  resource yang valid. Buat resource typo sungguhan dan assert error.
- [x] `PK-533` Tambahkan minimal satu tes perilaku per fitur baru di
  `examples/blog` atau `examples/commerce` (aturan AGENTS.md #3), idealnya
  lewat HTTP test harness.
- [x] `PK-534` **Snippet docs yang teruji.** Contoh Go penting situs dipindah ke
  `examples/docsnippets` dan ikut `go vet`/`go test -race`; mismatch API situs
  (builder author_id, policy `auth.User[T]` generik, CSV header-aware) dicatat
  dan snippet disesuaikan ke API aktual.
- [x] `PK-535` Tes concurrency cache field dengan `-race` (sudah aman;
  tambahkan tes paralel untuk mengunci).

---

## C. Dokumentasi yang perlu diperbaiki (audit situs v0.1.1)

- [x] `DOC-301` Contoh `ExportCSV` wajib argumen tipe eksplisit.
- [x] `DOC-302` Semua contoh `curl` menjelaskan prasyarat sesi auth + CSRF
  (header `X-CSRF-TOKEN`/cookie `XSRF-TOKEN` atau `Sec-Fetch-Site:
  same-origin`), atau sediakan contoh token.
- [x] `DOC-303` Contoh tes memakai `admin.Article`, bukan `admin.Post`.
- [x] `DOC-304` Contoh allowlist/ReadOnly yang kontradiktif
  (`ReadOnly("body")` + `AllowCreate(... "body")`); jelaskan bahwa proteksi
  field sekarang selalu menang.
- [x] `DOC-305` Contoh CSV impor memakai header yang benar-benar dikenali
  atau jelaskan opsi header eksplisit (`PK-509`).
- [x] `DOC-306` Tambahkan simbol yang hilang ke tabel referensi: `Field`,
  `Relation`, `Policy`, `Handlers`, `DefaultRoutePrefix`, dan semua simbol
  baru v0.2.0 (`Column`, `FormField`, `Filter`, `ActionDef`,
  `PanelSchema`, `ResourceSchema`, `ParseListQuery`, `RowAction`,
  `BulkAction`, `MetaPath`, dll).
- [x] `DOC-307` Perbarui bagian codegen: POST saat ini stub `cli-only`,
  rute codegen di luar middleware auth, dan hanya aktif local/dev/demo.
- [x] `DOC-308` Jelaskan dua envelope error (`error/errors` panelkit vs
  `message` framework), `failed:null→[]`, respons 400 `invalid per_page`,
  dan peringatan list tanpa batas.
- [x] `DOC-309` Perbarui `docs/architecture.md`: pindahkan cursor dari
  "kandidat" ke "sudah ada"; koreksi urutan ReadOnly pada Create; catat
  keputusan mounting web vs API dan batasan PK kustom.
- [x] `DOC-310` Perbarui README: konsumsi lokal memakai `go.work` (bukan
  `replace` di `go.mod` publik); prasyarat auth/CSRF quick start.
- [x] `DOC-311` Dokumentasikan fitur v0.2.0: `/meta`, filter/sort, validasi,
  aksi row/bulk, dengan contoh request/response lengkap.
- [x] `DOC-312` Tambahkan halaman/section "Schema contract" yang merujuk
  `docs/plan/05-schema-contract.md`.

---

## D. Kesenjangan fitur vs Filament (ringkasan status audit)

Pada snapshot v0.1.1: Resource backend PARTIAL, Policy PARTIAL,
Import/Export PARTIAL, Testkit PARTIAL; Panel/Nav, Form schema, Table
column/sort/filter, Infolist, Action, Widget, Relation manager, Page,
Notification, Theming, i18n = NONE.

Increment v0.2.0 mengubah status menjadi:

- Panel/nav: **PARTIAL→ dasar selesai** (`PK-102/103/104`).
- Table sort/filter: **PARTIAL→ dasar selesai** (`PK-220/221`).
- Form schema + validasi: **PARTIAL** (`PK-140`–`PK-145`, `PK-190`).
- Actions/bulk: **PARTIAL→ dasar selesai** (`PK-280/281`).
- Table columns metadata: **PARTIAL** (`PK-200/201`).

Sisanya mengikuti [`01-filament-parity.md`](./01-filament-parity.md) dan
[`04-roadmap.md`](./04-roadmap.md).

---

## E. Catatan kompatibilitas

- Semua penambahan v0.2.0 bersifat opt-in; resource lama tanpa schema tetap
  berjalan (schema diturunkan otomatis).
- Satu-satunya perubahan perilaku yang bisa memengaruhi host: allowlist
  eksplisit tidak lagi bisa menulis field ReadOnly/Sensitive/PK. Itu adalah
  perbaikan keamanan; aplikasi konsumen tidak memakai pola kontradiktif ini
  pada deklarasi resource-nya (allowlist berisi kolom bisnis biasa).
- Nama resource sekarang harus slug; seluruh resource contoh dan aplikasi
  konsumen sudah memenuhi pola.

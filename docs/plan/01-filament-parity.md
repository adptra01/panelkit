# 01 — Paritas Fitur Filament (v3–v5)

Sumber: riset dokumentasi Filament 5.x/4.x/3.x (Desember 2026). Filament
memakai objek PHP + Livewire + HTML server-rendered; kita **mengadaptasi
konsep dan kontrak UX**, bukan menyalin API. Di stack kita:

- **Go/panelkit** = schema descriptor + endpoint JSON + eksekusi aturan.
- **React UI kit** = renderer schema (setara komponen Filament).
- **Laragen** = generator YAML → Go + halaman Inertia tipis.

Legenda status mengacu kode panelkit `master` (increment v0.2.0 WIP) dan UI
kit aplikasi yang ada.

---

## A. Panel, navigasi, dan shell

| Status | Task ID | Fitur Filament | Adaptasi |
|---|---|---|---|
| `[~]` | `PK-101` | Panel provider (prefix, brand, middleware) | `panelkit.Package{Name, RoutePrefix}`; prefix sudah ada; tambah `Name/Brand` |
| `[x]` | `PK-102` | Navigation groups + item (label, icon, sort, hidden) | `NavGroup/NavItem`, `Resource.Labels/Navigation/HiddenFromNavigation`, `buildNavigation` |
| `[x]` | `PK-103` | Endpoint metadata panel | `GET {prefix}/meta` (terfilter policy) |
| `[x]` | `PK-104` | Metadata satu resource | `GET {prefix}/meta/{resource}` |
| `[ ]` | `PK-105` | Navigation badge/count | `NavItem.Badge` + `BadgeProvider func(ctx) (int, tone)` hook host; jangan hitung otomatis semua tabel |
| `[ ]` | `PK-106` | Breadcrumb & judul halaman | schema `Label/PluralLabel` sudah ada; UI kit yang merender breadcrumb (`UI-402`) |
| `[ ]` | `PK-107` | Cluster / grup resource bertingkat | `NavItem.Parent`; validasi siklus; UI sub-nav |
| `[ ]` | `PK-108` | Global search lintas resource | `GET {prefix}/search?q=` dengan `Searchable` tiap resource + `recordTitle`; batas hasil; policy per resource |
| `[ ]` | `UI-401` | `AdminShell`/sidebar/topbar/command palette | React: sidebar dari `/meta`, tema, mobile drawer, palette untuk `PK-108` |
| `[ ]` | `OPS-502` | Keputusan strategi UI panelkit | (a) schema-only + UI kit di host (sekarang), atau (b) `embed.FS` SPA bawaan. Dokumen ADR sebelum embed |

Checklist detail shell:

- [ ] `PK-105` badge navigasi dengan provider host (bukan query otomatis).
- [ ] `PK-108` global search: gabungkan hasil per resource, hormati policy, batas `limit`.
- [ ] `PK-109` `recordTitleAttribute` untuk label representasi record.
- [ ] `UI-401` sidebar grup + active state + collapsible + mobile scrim.
- [ ] `UI-402` breadcrumb, page header, slot header actions.
- [ ] `UI-403` command palette (Ctrl/Cmd+K) memakai endpoint search.
- [ ] `DOC-311` dokumentasi cara mount shell di aplikasi Inertia host.

---

## B. Resource & halaman CRUD

Filament: `ListRecords`, `CreateRecord`, `EditRecord`, `ViewRecord`, halaman
kustom, simple/modal resource.

| Status | Task ID | Fitur | Adaptasi |
|---|---|---|---|
| `[x]` | `PK-120` | Resource + 5 aksi CRUD JSON | `NewResource[T]`, handler Index/Show/Create/Update/Destroy |
| `[x]` | `PK-121` | Policy per aksi | `Policy func(ctx, action, res) error` |
| `[~]` | `PK-122` | Halaman list/create/edit/view | JSON API ada; halaman Inertia dihasilkan Laragen + UI kit; mode modal belum |
| `[ ]` | `PK-123` | Simple/modal resource | Opsi schema `presentation: "page"|"modal"`; UI memakai dialog form |
| `[ ]` | `PK-124` | Halaman kustom | Registry `Page{Path, Title, Schema/Handler}` dalam prefix + middleware sama |
| `[ ]` | `PK-125` | Resource pages metadata | `ResourceSchema.Pages[]` (key/kind/path/component) |
| `[ ]` | `PK-126` | Eloquent query scoping | Hook `Scope func(ctx, *model.Builder[T]) *model.Builder[T]` untuk tenant/soft-delete/ownership |
| `[ ]` | `PK-127` | Transaksi create/update + aksi | Bungkus multi-write (aksi/relasi) dalam `db.Transaction` |

Checklist:

- [ ] `PK-123` mode modal untuk resource sederhana (schema + `UI-420`).
- [ ] `PK-124` custom page registry dengan auth group yang sama.
- [ ] `PK-125` `pages` di `ResourceSchema`.
- [ ] `PK-126` query scope hook generik (tanpa asumsi tenant).
- [ ] `PK-127` transaksi untuk aksi yang menulis banyak tabel.

---

## C. Form schema, field, layout, validasi

Filament memisahkan data, validasi, UI, dan relasi pada tiap field.

### C1. Field components

| Status | Task ID | Komponen Filament | Padanan |
|---|---|---|---|
| `[x]` | `PK-140` | TextInput (text/number) | `FormField{Component:text/number}` + konversi int/float/bool/time |
| `[x]` | `PK-141` | Textarea | `ComponentTextarea`, `Rows` |
| `[x]` | `PK-142` | Checkbox/Toggle | `ComponentCheckbox` (toggle adalah varian UI) |
| `[x]` | `PK-143` | Select statis | `ComponentSelect` + `Options` |
| `[x]` | `PK-144` | DatePicker/DateTimePicker | `ComponentDate/DateTime`; format parse sudah multi-layout |
| `[x]` | `PK-145` | Hidden | `ComponentHidden` |
| `[ ]` | `PK-146` | Select relasi (options source) | `OptionsSource{Resource,ValueField,LabelField,SearchFields}` + endpoint `GET /{resource}/options` |
| `[ ]` | `PK-147` | Radio / CheckboxList | `ComponentRadio`, `ComponentCheckboxList` |
| `[ ]` | `PK-148` | TagsInput | `ComponentTags` (array string; simpan JSON atau tabel pivot host) |
| `[ ]` | `PK-149` | KeyValue | `ComponentKeyValue` (objek string→string) |
| `[ ]` | `PK-150` | Repeater | `ComponentRepeater` + nested schema + validasi path `items.0.name` |
| `[ ]` | `PK-151` | Builder (blok) | `ComponentBuilder` dengan blok `{type, schema}` |
| `[ ]` | `PK-152` | FileUpload | `ComponentFile`; **butuh keputusan storage**; endpoint upload + signed URL host |
| `[ ]` | `PK-153` | RichEditor/MarkdownEditor | `ComponentMarkdown`/`RichText`; sanitasi HTML di host |
| `[ ]` | `PK-154` | ColorPicker | `ComponentColor` |
| `[ ]` | `PK-155` | Slider | `ComponentSlider` (min/max/step) |
| `[ ]` | `PK-156` | Password input + reveal | `ComponentPassword`; host mengatur hash |
| `[ ]` | `PK-157` | Masked input / datalist / autocomplete | Props tambahan pada `FormField.Props` |

### C2. Atribut field

Yang sudah di schema: `Label, Placeholder, Help, Required, Disabled,
ReadOnly, Options, Min/Max, MinLength/MaxLength, Pattern(+Error), ColSpan,
Rows, Default`.

Checklist atribut lanjutan:

- [ ] `PK-160` `Hint`/hint icon + tooltip.
- [ ] `PK-161` `Prefix`/`Suffix` (teks/ikon) dan `PrefixIcon`.
- [ ] `PK-162` `Autocomplete`, `InputMode`, `Step`.
- [ ] `PK-163` `Autofocus`, `SelectablePlaceholder`.
- [ ] `PK-164` `VisibleWhen`/`RequiredWhen` kondisi deklaratif AST sederhana (`{field, op, value}`), bukan string kode.
- [ ] `PK-165` `DisabledOn`/`HiddenOn` berdasarkan operation create/edit/view.
- [ ] `PK-166` `ColumnSpan` responsif (`{sm,md,lg}`) — sekarang integer tunggal.
- [ ] `PK-167` `Default` dievaluasi server-side untuk `__now`/`__user` (jangan percaya default klien).
- [ ] `PK-168` `OptionsSource` dengan pencarian server + debounce.
- [ ] `PK-169` `Exists`/`Unique` validation hook (butuh DB; sediakan `Rule` hook host, bukan logika domain).
- [ ] `PK-170` Pesan validasi yang dapat dikustom + i18n key (`PK-330`).

### C3. Layout form

| Status | Task ID | Layout Filament |
|---|---|---|
| `[~]` | `PK-180` | Grid sederhana via `ColSpan`; belum ada node layout |
| `[ ]` | `PK-181` | Section (title/description/icon/collapsible) |
| `[ ]` | `PK-182` | Fieldset |
| `[ ]` | `PK-183` | Tabs + persist query/localStorage |
| `[ ]` | `PK-184` | Wizard/Step dengan validasi per langkah |
| `[ ]` | `PK-185` | Group/Flex/Callout |
| `[ ]` | `PK-186` | Schema layout rekursif (`LayoutNode{kind, children}`) — lihat kontrak `05` |

### C4. Validasi

- [x] `PK-190` required, panjang, pola regex, opsi, rentang angka (murni).
- [x] `PK-191` konversi tipe int/float/bool/time dengan error 422.
- [ ] `PK-192` aturan `email`, `url`, `numeric`, `in`, `confirmed`, `between`, `date` sebagai rule deklaratif.
- [ ] `PK-193` `Unique`/`Exists` via hook/DB (integrasi `validation.For` di Laragen; panelkit sediakan `ValidationHook`).
- [ ] `PK-194` error bersarang untuk repeater (`errors["items.0.sku"]`).
- [ ] `PK-195` konsistensi envelope: panelkit `{message,error,errors}` vs framework `{message}` — dokumentasikan (`DOC-312`).
- [ ] `PK-196` body JSON malformed → 400 (sekarang `web.Fail` → 500), lihat `PK-211`.

---

## D. Tabel: kolom, sort, search, filter, paginasi

### D1. Kolom

| Status | Task ID | Fitur |
|---|---|---|
| `[x]` | `PK-200` | Deskriptor `Column` (label, type, sortable, align, prefix/suffix, options/colors) |
| `[x]` | `PK-201` | Derivasi kolom otomatis dari field model |
| `[ ]` | `PK-202` | Kolom badge dengan `colorMap` (schema sudah punya `Colors/Options`; UI belum) |
| `[ ]` | `PK-203` | Kolom ikon boolean |
| `[ ]` | `PK-204` | Kolom gambar/avatar (URL dari host) |
| `[ ]` | `PK-205` | Kolom tanggal/uang/angka dengan format deklaratif |
| `[ ]` | `PK-206` | Kolom relasi dot-notation (`author.name`) — butuh eager load/join |
| `[ ]` | `PK-207` | Kolom count/aggregate (`items_count`) via `WithCount` |
| `[ ]` | `PK-208` | Kolom editable inline (toggle/select/text) dengan endpoint update + policy |
| `[ ]` | `PK-209` | Kolom toggleable (show/hide) + persist preferensi |
| `[ ]` | `PK-210` | Kolom copyable, tooltip, limit/truncate |
| `[ ]` | `PK-211` | Kolom virtual/accessor dari host |

### D2. Sorting & search

- [x] `PK-220` `sort=field` / `sort=-field` / `direction=asc|desc` dengan allowlist field.
- [x] `PK-221` sort diterapkan di mode list biasa.
- [ ] `PK-222` sort multi-kolom (`sort=status,-created_at`).
- [ ] `PK-223` default sort dari schema (`default_sort`).
- [ ] `PK-224` search dengan escape wildcard `%`/`_` (sekarang input dibungkus `%...%` tanpa escape).
- [ ] `PK-225` search per-kolom (individual column search).
- [ ] `PK-226` search relasi (join/exists) setelah relasi didukung.
- [ ] `PK-227` full-text search opsional via `WhereFullText` (PostgreSQL).

### D3. Filter

Yang sudah: `filter[field]=v`, `filter[field][op]=v`, operator
`eq/ne/gt/ge/lt/le/like/in/null/not_null` + alias `gte/lte/neq/contains`,
allowlist filter & operator, konversi tipe.

Checklist lanjutan:

- [ ] `PK-240` Filter select statis (schema `Filter.Options`).
- [ ] `PK-241` Filter boolean/ternary (true/false/semua).
- [ ] `PK-242` Filter tanggal & rentang tanggal (`created_from`, `created_to` atau op `between`).
- [ ] `PK-243` Filter rentang angka (`min`/`max`).
- [ ] `PK-244` Filter relasi (options source + `WhereIn` subquery).
- [ ] `PK-245` Filter multiple values (`filter[status][in]=draft,published` sudah; multi-select UI).
- [ ] `PK-246` Query builder kompleks (AND/OR nested) — jangka panjang; pertimbangkan AST, bukan SQL mentah.
- [ ] `PK-247` Indikator filter aktif + reset + persist URL/session.
- [ ] `PK-248` Batas jumlah filter & panjang value untuk keamanan.

### D4. Paginasi

- [x] `PK-260` Cursor keyset int64 (`CursorPage`).
- [x] `PK-261` `per_page` default 50, clamp 500.
- [ ] `PK-262` Paginasi nomor halaman memakai `model.Builder.Paginate` + `pagination.Paginator` (kontrak sama dengan UI kit Laragen).
- [ ] `PK-263` Pilihan `per_page` yang diizinkan schema (`[10,15,25,50,100]`).
- [ ] `PK-264` Mode `all` dibatasi keras (jangan pernah tanpa LIMIT untuk tabel besar).
- [ ] `PK-265` Cursor generik untuk PK string (sekarang `EncodeCursor(int64)`; audit `PK-302`).
- [ ] `PK-266` Summary/aggregate bawah tabel (count/sum/avg) dengan endpoint ringan.
- [ ] `PK-267` Grouping baris + summary grup (jangka panjang).

### D5. Tampilan tabel lanjutan

- [ ] `UI-430` Header kolom klik-sort dengan indikator arah.
- [ ] `UI-431` Checkbox selection + bulk toolbar.
- [ ] `UI-432` Filter bar/dropdown + filter chips.
- [ ] `UI-433` Empty state kustom (judul/body/aksi).
- [ ] `UI-434` Loading skeleton/deferred.
- [ ] `UI-435` Responsive: tabel → kartu pada layar sempit.
- [ ] `UI-436` Column manager (show/hide/reorder).
- [ ] `UI-437` Striped/hover/density.
- [ ] `UI-438` Polling/auto-refresh opsional.

---

## E. Actions (row, bulk, header, modal)

Yang sudah: `RowAction[T]`, `BulkAction[T]`, metadata `ActionDef`
(Label/Icon/Color/Confirm), route:

- `POST /{resource}/{id}/actions/{action}`
- `POST /{resource}/bulk/{action}`

Checklist Filament:

- [x] `PK-280` Aksi row bertipe generik + handler.
- [x] `PK-281` Aksi bulk dengan normalisasi `ids` (array/form/comma).
- [x] `PK-282` Konfirmasi metadata (`confirm`, `confirm_button`).
- [ ] `PK-283` Aksi header/halaman (tanpa id) — `POST /{resource}/actions/{action}`.
- [ ] `PK-284` Action modal dengan form schema + validasi (dua langkah mount/run atau satu endpoint dengan body).
- [ ] `PK-285` Action result envelope: `{ok, notification, redirect, refresh, errors}`.
- [ ] `PK-286` Notifikasi sukses/gagal terstandar.
- [ ] `PK-287` Action group/dropdown metadata.
- [ ] `PK-288` Visibility condition (`visibleWhen`) dievaluasi server saat schema disusun.
- [ ] `PK-289` Rate limiting aksi sensitif (middleware host).
- [ ] `PK-290` Bulk select-all-by-query (bukan hanya ID terpilih) dengan batas maksimum.
- [ ] `PK-291` Aksi bawaan: replicate, restore, force-delete (butuh soft delete `PK-320`), import/export.
- [ ] `UI-440` `ActionButton`/`ActionMenu`/`ConfirmDialog`/`ActionModal`/`BulkActionBar`.
- [ ] `UI-441` `ActionRunner` (loading, error 422, toast, redirect, refresh tabel).

---

## F. Infolist / detail

- [x] `PK-300` Endpoint show mengembalikan record.
- [ ] `PK-301` `InfolistSchema` terpisah dari form (sections/grid/entries).
- [ ] `PK-302` Entry types: text, icon, image, color, code, key-value, repeatable, list/badge.
- [ ] `PK-303` Format tanggal/uang/angka/copyable/limit.
- [ ] `PK-304` Relation entries (dot notation) setelah relasi.
- [ ] `UI-450` `Infolist` + `EntryRenderer`; upgrade `ResourceDetail`.

---

## G. Relation managers

Filament: HasMany, HasManyThrough, BelongsToMany, MorphMany, MorphToMany;
attach/detach/associate/dissociate; pivot fields.

- [ ] `PK-320` Deklarasi relasi yang kaya (tipe, foreign key, pivot, label) — `Relation` sekarang hanya name/target.
- [ ] `PK-321` Endpoint options BelongsTo (`GET /{resource}/options`).
- [ ] `PK-322` Relation manager read-only: `GET /{resource}/{id}/relations/{relation}`.
- [ ] `PK-323` Create/edit/delete related ter-scope parent.
- [ ] `PK-324` BelongsToMany attach/detach/sync + pivot fields (verifikasi API relasi framework).
- [ ] `PK-325` Associate/dissociate untuk HasMany.
- [ ] `PK-326` Otorisasi parent + child; pastikan parent tidak bisa diakses lintas scope.
- [ ] `PK-327` Eager loading `.With(...)` / `WithCount` di list/show.
- [ ] `UI-460` `RelationManager` + tabs + attach/associate modal.
- [ ] `LG-260` Generator: FK/migrasi/model relasi/template (lihat `02`).

---

## H. Widget & dashboard

- [ ] `PK-340` Kontrak `WidgetSchema{id,kind,title,span,props,data_endpoint}`.
- [ ] `PK-341` `StatsWidget` data provider hook (count/sum/avg dengan filter).
- [ ] `PK-342` `ChartWidget` descriptor (tipe chart + data dari host; jangan paksa dependensi chart di Go).
- [ ] `PK-343` `TableWidget` memakai ResourceSchema ringkas.
- [ ] `PK-344` Registry widget + endpoint `GET /meta/widgets` atau `/dashboard`.
- [ ] `UI-470` `WidgetGrid`, `StatCard`, `ChartCard` (pustaka chart dipilih host, mis. Recharts), `TableWidget`.
- [ ] `LG-280` YAML `widgets` + stub provider + halaman dashboard.

Catatan: metrik spesifik domain **tidak** boleh masuk panelkit; panelkit
hanya menyediakan kontrak dan agregat generik bila aman.

---

## I. Notifikasi

- [ ] `PK-360` DTO notifikasi stabil `{id,title,body,status,icon,duration_ms,actions}`.
- [ ] `PK-361` Adapter opsional ke subsistem notifikasi framework.
- [ ] `PK-362` Endpoint notifikasi database (list/read/read-all/unread-count) — hanya jika host mengaktifkan.
- [ ] `PK-363` Opsional SSE `web.EventStream` untuk update real-time.
- [ ] `UI-480` `ToastProvider` + adapter flash Inertia + `NotificationBell/Center`.

---

## J. Testing gaya Filament

Filament menyediakan assertion tabel/form/aksi/relasi. Padanan kita:

- [x] `PK-380` `panelkittest.ValidPackage` + `ErrorContains`.
- [ ] `PK-381` HTTP test harness + DB (SQLite/PostgreSQL) untuk lifecycle, policy, status, envelope.
- [ ] `PK-382` Helper assertion JSON: `AssertListContainsIDs`, `AssertValidationErrors`, `AssertActionOK`.
- [ ] `PK-383` Helper auth actor + seeding/refresh.
- [ ] `PK-384` Contoh fitur di `examples/blog` & `examples/commerce` sebagai bukti (aturan AGENTS.md #3).
- [ ] `PK-385` Perbaiki dua tes contoh yang salah nama (tidak benar-benar menguji typo).
- [ ] `UI-490` Vitest + Testing Library untuk renderer schema (fixture blog/commerce).
- [ ] `OPS-510` CI panelkit dengan service PostgreSQL (sekarang tanpa DB).

---

## K. Code generation & DX

- [x] `LG-100` Laragen sync YAML → Go + halaman tipis + golden test.
- [ ] `LG-110`–`LG-180` lihat dokumen `02` (Blueprint parity & task U0–U18).
- [ ] `PK-390` Rute HTTP codegen saat ini hanya stub `cli-only`; jujurkan sebagai info-only atau hapus; generator tetap CLI.
- [ ] `DOC-320` Situs dokumentasi diperbarui per fitur v0.2.0 + contoh yang teruji kompilasi.

---

## L. Theming, i18n, aksesibilitas

- [ ] `PK-400` Design tokens netral (warna, radius, spacing) dalam kontrak schema.
- [ ] `UI-500` Dark mode kit (sekarang kit light-only; situs docs sudah punya tema).
- [ ] `PK-401` Kunci pesan error untuk i18n (default English; paket bahasa host).
- [ ] `UI-501` Aksesibilitas: fokus dialog, Escape, aria, label, kontras, keyboard table.
- [ ] `UI-502` Status loading/error yang jelas dan tidak menghapus nilai form saat error.

---

## M. Prioritas "rasa Filament" tercepat

Urutan yang memberikan pengalaman maksimal dengan risiko terkecil:

1. **M0–M2** — kontrak schema + `/meta` + tabel yang bisa search/sort/filter.
2. **M3–M4** — form schema + validasi + detail + delete + toast.
3. **M5** — filter lanjutan + bulk/row action + konfirmasi.
4. **M6** — action modal.
5. **M7** — relasi (options → relation manager).
6. **M8–M11** — form lanjutan, widget, notifikasi, codegen, theming.

Detail milestone dan dependensi ada di [`04-roadmap.md`](./04-roadmap.md).

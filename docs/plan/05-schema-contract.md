# 05 — Kontrak Schema JSON panelkit

Dokumen ini mengunci kontrak antara **Go runtime**, **klien React**, dan
**generator Laragen**. Bagian "v1 (diimplementasikan)" adalah bentuk yang
sudah ada di working tree; bagian "target" adalah evolusi yang direncanakan
dan belum tentu stabil.

- Versi kontrak saat ini: **`panelkit.dev/schema/v1`** (belum ada field
  `schema_version` di JSON; penambahan field versi adalah task `PK-128`).
- Semua path relatif terhadap prefix package (default `/panelkit`; aplikasi
  konsumen memakai `/simrskit` sebagai pilihan host).
- Semua endpoint data berada di balik middleware autentikasi host.

---

## 1. Endpoint

| Method & path | Fungsi | Status |
|---|---|---|
| `GET {prefix}/meta` | Skema panel: navigasi + semua resource yang lolos `viewAny` | v1 |
| `GET {prefix}/meta/{resource}` | Skema satu resource (403/404) | v1 |
| `GET {prefix}/{resource}` | List: array, atau `CursorPage` bila mode kursor | v1 |
| `POST {prefix}/{resource}` | Create (201/422) | v1 |
| `GET {prefix}/{resource}/{id}` | Detail (200/404) | v1 |
| `PUT/PATCH {prefix}/{resource}/{id}` | Update parsial (200/404/422) | v1 |
| `DELETE {prefix}/{resource}/{id}` | Hapus (204/404) | v1 |
| `POST {prefix}/{resource}/{id}/actions/{action}` | Row action | v1 |
| `POST {prefix}/{resource}/bulk/{action}` | Bulk action, body `{"ids":[...]}` | v1 |
| `GET {prefix}/{resource}/options` | Opsi relasi/select | target `PK-146` |
| `GET {prefix}/{resource}/{id}/relations/{relation}` | Relation manager | target `PK-322` |
| `GET {prefix}/search?q=` | Global search | target `PK-108` |
| `GET {prefix}/meta/widgets` | Widget descriptors | target `PK-344` |

---

## 2. Query parameter list

| Parameter | Contoh | Keterangan |
|---|---|---|
| `q` | `?q=halo` | Pencarian LIKE OR pada `Searchable` |
| `sort` | `?sort=title` atau `?sort=-created_at` | Kolom harus field yang dideklarasikan & non-sensitive |
| `direction` | `?sort=title&direction=desc` | `asc`/`desc`; awalan `-` menimpa ke desc |
| `filter[field]` | `?filter[status]=published` | Operator default `eq` |
| `filter[field][op]` | `?filter[age][gte]=18` | Lihat operator |
| `cursor` | `?cursor=djE6Mg` | Kursor keyset |
| `per_page` | `?per_page=25` | Default 50, clamp 500; kehadirannya mengaktifkan mode kursor |
| `paginate` | `?paginate=cursor` | Paksa mode kursor |

Operator kanonik: `eq, ne, gt, ge, lt, le, like, in, null, not_null`.
Alias yang diterima: `gte→ge`, `lte→le`, `neq→ne`, `contains→like`,
`isnull→null`, `notnull→not_null`.

Aturan:

- Field filter harus diizinkan: bila resource mendeklarasikan `Filters`,
  hanya field+operator di sana yang diterima; bila tidak, semua field
  non-sensitive boleh dengan operator default per tipe.
- Nilai dikonversi ke tipe Go field; kegagalan konversi → `400`.
- Mode kursor mengunci order by primary key; `sort` diabaikan pada mode ini
  (filter tetap berlaku).

---

## 3. Bentuk `PanelSchema` (v1)

```json
{
  "name": "Panelkit",
  "prefix": "/panelkit",
  "resources": [ /* ResourceSchema */ ],
  "navigation": [
    {
      "label": "Blog",
      "items": [
        { "name": "posts", "label": "Posts", "icon": "file-text",
          "group": "Blog", "sort": 30, "url": "posts" }
      ]
    }
  ]
}
```

`Navigation` dikelompokkan per `Group`; item `NavHidden` tidak muncul;
urutan grup mengikuti kemunculan pertama resource, item diurutkan `Sort`.

---

## 4. Bentuk `ResourceSchema` (v1)

```json
{
  "name": "posts",
  "label": "Post",
  "plural_label": "Posts",
  "group": "Blog",
  "icon": "file-text",
  "sort": 30,
  "primary_key": "id",
  "read_only": false,
  "searchable": ["title", "body"],
  "capabilities": {
    "create": true, "update": true, "delete": true,
    "search": true, "cursor": true, "filters": true,
    "sort": true, "actions": true
  },
  "endpoints": {
    "list": "/panelkit/posts",
    "create": "/panelkit/posts",
    "show": "/panelkit/posts/{id}",
    "update": "/panelkit/posts/{id}",
    "delete": "/panelkit/posts/{id}",
    "meta": "/panelkit/meta/posts"
  },
  "columns": [ /* Column */ ],
  "form": [ /* FormField */ ],
  "filters": [ /* Filter */ ],
  "row_actions": [ /* ActionDef */ ],
  "bulk_actions": [ /* ActionDef */ ],
  "relations": [ { "name": "author", "target": "authors" } ]
}
```

### Column

```json
{
  "name": "status",
  "label": "Status",
  "type": "badge",
  "sortable": true,
  "searchable": false,
  "toggleable": false,
  "hidden": false,
  "align": "left",
  "prefix": "", "suffix": "",
  "options": { "draft": "Draft", "published": "Published" },
  "colors": { "draft": "gray", "published": "green" }
}
```

`type` saat ini: `text|number|bool|datetime|badge`. Bila `Columns` kosong,
panelkit menurunkan kolom dari field model (field sensitive disembunyikan,
semua kolom ditandai `sortable`).

### FormField

```json
{
  "name": "title",
  "label": "Title",
  "component": "text",
  "type": "string",
  "placeholder": "",
  "help": "",
  "required": true,
  "disabled": false,
  "read_only": false,
  "options": [ { "value": "draft", "label": "Draft" } ],
  "min": null, "max": null,
  "min_length": 3, "max_length": 160,
  "pattern": "", "pattern_error": "",
  "col_span": 0, "rows": 0,
  "default": null
}
```

`component`: `text|textarea|number|checkbox|select|date|datetime|hidden`.
Bila `Form()` tidak dipanggil, form diturunkan dari kolom create allowlist.

### Filter

```json
{
  "name": "status",
  "label": "Status",
  "field": "status",
  "kind": "select",
  "operators": ["eq", "in"],
  "options": [ { "value": "draft", "label": "Draft" } ]
}
```

`kind`: `text|select|boolean|date|number`.

### ActionDef

```json
{
  "name": "publish",
  "label": "Publish",
  "icon": "rocket",
  "color": "success",
  "confirm": "Publish post ini?",
  "confirm_button": "Publish",
  "bulk": false
}
```

---

## 5. Respons aksi (v1)

Sukses tanpa nilai balik:

```json
{ "ok": true }
```

Dengan nilai balik dari handler:

```json
{ "ok": true, "result": { "invoice_number": "INV-001" } }
```

Error aksi: `422 {"error":"..."}`; aksi tidak dikenal `404`; policy menolak
`403`.

**Target** envelope aksi (belum diimplementasikan, `PK-285`):

```json
{
  "ok": true,
  "notification": { "title": "Tersimpan", "status": "success" },
  "redirect": { "url": "/posts" },
  "refresh": { "table": true, "record": true },
  "errors": {}
}
```

---

## 6. Error envelope

Validasi panelkit (422):

```json
{
  "message": "this field is required",
  "error": "this field is required",
  "errors": { "title": "this field is required" }
}
```

Kesalahan query (400): `{"error":"filter field \"ghost\" is not allowed"}`.

Error yang dilempar ke `web.Fail` (lookup/DB/decode) mengikuti negosiasi
framework: JSON `{"message":"..."}` atau halaman HTML. Penyeragaman
direncanakan pada `PK-507`.

---

## 7. Bentuk data list

Mode array (default, tanpa paginasi):

```json
[ { "id": 1, "title": "Halo" } ]
```

Mode kursor:

```json
{
  "data": [ /* ... */ ],
  "next_cursor": "djE6Mg",
  "per_page": 2,
  "has_more": true
}
```

---

## 8. Target kontrak lanjutan (belum stabil)

Mengikuti riset Filament, kontrak akan diperluas tanpa menghapus field v1:

1. `schema_version: "panelkit.dev/resource/v1alpha1"`.
2. `pages[]`, `record_title_attribute`, `global_search`.
3. Layout form rekursif:

   ```json
   { "kind": "section", "title": "Konten", "columns": 2,
     "children": [ { "kind": "field", "name": "title", "span": 2 } ] }
   ```

4. `infolist` dengan `entries[]`.
5. `table` object (bukan hanya `columns[]`): `search`, `sort.default`,
   `pagination`, `features`, `empty_state`, `record_actions`,
   `bulk_actions`.
6. `actions` map dengan `endpoint`, `method`, `confirmation`, `modal.schema`,
   `visible_when`, `success_notification`.
7. `relations[]` dengan endpoint nested dan kapabilitas attach/detach.
8. `widgets[]` dengan `kind: stats|chart|table|custom` dan `data_endpoint`.
9. `options_source` untuk select relasi.

Prinsip evolusi: field baru opsional; klien lama mengabaikan field tak
dikenal; perubahan yang menghapus/mengubah makna field v1 menaikkan versi
kontrak dan dicatat di release notes.

---

## 9. Contoh konsumsi React minimal

```ts
const schema = await fetch('/panelkit/meta/posts').then((r) => r.json());

const params = new URLSearchParams({
  q: search,
  sort: '-created_at',
  'filter[status]': 'published',
});
const rows = await fetch(`/panelkit/posts?${params}`).then((r) => r.json());
```

UI kit lengkap (DataTable/SchemaForm/ActionRunner) adalah task `UI-401`
ke atas di `01-filament-parity.md`.

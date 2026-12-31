# 04 — Roadmap, Urutan Task & Kriteria Selesai

Roadmap ini menggabungkan tiga sumber: riset Filament (M0–M11), audit
panelkit (Milestone A–D), dan task Laragen (U0–U18). Prinsip: **fondasi
kontrak & kebenaran dulu, lalu pengalaman tabel/form, lalu relasi/ekosistem.**

---

## 1. Urutan besar

```
R0 Kebenaran & keamanan  ──► R1 Kontrak schema v1 ──► R2 Tabel & form hidup
        │                          │                         │
        └─► R3 Tes HTTP/DB ◄───────┴──────────► R4 UI kit schema-driven
                                   │
                    R5 Aksi/filter lanjutan ──► R6 Relasi ──► R7 Widget/Notif
                                   │
                    L0–L5 Laragen (paralel setelah kontrak R1 stabil)
```

Laragen dapat berjalan paralel setelah **kontrak schema** (`05`) disepakati,
tetapi tidak boleh mengubah kontrak panelkit secara sepihak.

---

## 2. Milestone panelkit

### R0 — Kebenaran & keamanan (sebagian selesai)

| Task | Isi | Status |
|---|---|---|
| `PK-501` | Proteksi field dari allowlist | `[x]` |
| `PK-502` | Mutex cache field | `[x]` |
| `PK-503` | Validasi slug + reservasi nama | `[x]` |
| `PK-504` | Perbaiki PK kustom + cursor generik | `[ ]` |
| `PK-505` | Opsi mount API vs web/CSRF | `[ ]` |
| `PK-506/507` | Error 400 vs 500 + envelope konsisten | `[ ]` |
| `PK-508/509` | ExportCSV + opsi header CSV | `[ ]` |
| `PK-513/514/515` | Escape LIKE, batas list, `failed:[]` | `[ ]` |

**DoD:** `go vet`, `go test -race`, govulncheck, domain gate hijau; tes baru
mengunci perilaku; tidak ada perubahan API yang merusak tanpa catatan rilis.

### R1 — Kontrak schema v1 (selesai di working tree)

- `[x]` `PK-102/103/104` navigasi + `/meta` + `/meta/{resource}`.
- `[x]` `PK-200/201` kolom + derivasi.
- `[x]` `PK-140`–`PK-145` form field dasar.
- `[x]` `PK-220/221` sort; `PK-240` dasar filter.
- `[x]` `PK-280/281` row/bulk action.
- `[x]` `PK-190/191` validasi + konversi.
- `[ ]` `PK-125` pages metadata; `PK-109` record title.
- `[ ]` Kunci versi kontrak (`schema_version`) — lihat `05`.

**DoD:** kontrak di `05` cocok dengan struct Go; ada golden JSON schema
fixture blog; contoh `examples/blog` memakai schema dan tervalidasi.

### R2 — Pengalaman tabel & form

- `[ ]` `PK-222/223` multi-sort + default sort.
- `[ ]` `PK-224` escape LIKE.
- `[ ]` `PK-241`–`PK-245` filter boolean/tanggal/angka/relasi.
- `[ ]` `PK-262/263` paginasi nomor + page-size options.
- `[ ]` `PK-192/193` rule email/url/in/exists hook.
- `[ ]` `PK-180`–`PK-186` layout form (section/grid/tabs).
- `[ ]` `PK-301/302` infolist schema.

### R3 — Bukti integrasi

- `[ ]` `PK-530` harness HTTP+DB + CI PostgreSQL.
- `[ ]` `PK-531`–`PK-535` cakupan primitive & examples.
- `[ ]` `PK-534` docs snippet compile-test.

### R4 — UI kit schema-driven (di repo aplikasi)

- `[ ]` `UI-401` shell/sidebar dari `/meta`.
- `[ ]` `UI-420` `SchemaForm` + field registry.
- `[ ]` `UI-430`–`UI-438` `DataTable` sort/filter/selection/pagination.
- `[ ]` `UI-440/441` action runner + modal.
- `[ ]` `UI-450` infolist.
- `[ ]` `UI-490` Vitest + fixture.

### R5 — Aksi & filter lanjutan

- `[ ]` `PK-283`–`PK-291` action header/modal/envelope/visibility/bulk-all.
- `[ ]` `PK-246` query builder AST (jangka panjang).
- `[ ]` `PK-266/267` summary/grouping.

### R6 — Relasi

- `[ ]` `PK-320`–`PK-327` (options → read-only relation manager → attach).
- `[ ]` `LG-230`–`LG-234` generator relasi.

### R7 — Ekosistem

- `[ ]` Widget `PK-340`–`PK-344` + `UI-470`.
- `[ ]` Notifikasi `PK-360`–`PK-363` + `UI-480`.
- `[ ]` Custom pages `PK-124`; global search `PK-108`.
- `[ ]` Theming/i18n/a11y `PK-400/401`, `UI-500–502`.
- `[ ]` Import/export lanjutan `PK-509` + job async.

---

## 3. Milestone Laragen (ringkas; detail di `02`)

| Milestone | Task | Prasyarat |
|---|---|---|
| L0 Kebersihan | `LG-200`–`LG-204` | — |
| L1 Metadata & tipe | `LG-210`–`LG-215` | kontrak `05` |
| L2 Query | `LG-220`–`LG-224` | `PK-220/240` |
| L3 Relasi | `LG-230`–`LG-234` | verifikasi API relasi framework |
| L4 Aksi/policy/nav | `LG-240`–`LG-243` | `PK-280` |
| L5 Ekosistem | `LG-250`–`LG-282` | UI kit stabil |

Setiap perubahan template Laragen wajib: `go test ./internal/...`,
`go test -update` hanya saat perubahan disengaja + review golden diff,
`go build ./...` aplikasi, dan `npm run types:check`.

---

## 4. Definition of Done umum

1. **Kode:** `gofmt`, `go vet`, `go test -race -count=1 ./...` hijau dengan
   `GOWORK=off`; govulncheck tidak menambah temuan.
2. **Domain gate:** `scripts/check-domain-leak.sh` bersih.
3. **Kontrak:** perubahan schema tercermin di `05` dan contoh.
4. **Dokumentasi:** perilaku/path/status baru dicatat di situs atau `docs/`.
5. **Contoh:** fitur inti baru dipakai di `examples/blog` atau
   `examples/commerce`; idealnya ada tes perilaku.
6. **Rilis:** perubahan kompatibel ditandai minor; perubahan perilaku
   keamanan/breaking dicatat di release notes; aplikasi konsumen di-pin ke
   tag publik (tanpa `replace` di `go.mod`).

---

## 5. Rekomendasi urutan eksekusi berikutnya

1. `PK-504` PK kustom + `PK-506/507` error envelope (fondasi kebenaran).
2. `PK-530` harness HTTP+DB + CI PostgreSQL agar fitur berikutnya punya bukti.
3. `PK-532/533` perbaiki examples + jadikan bukti schema/aksi.
4. `DOC-311/312` dokumentasikan v0.2.0 + rilis `v0.2.0`.
5. `UI-401` + `UI-430`–`UI-441` konsumsi `/meta` di UI kit aplikasi.
6. `LG-210/211/220/221` metadata + enum + sort/filter di generator.
7. Relasi (R6/L3) setelah query layer dan UI table stabil.

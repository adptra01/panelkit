# Panelkit Product Plan — Menuju Paritas Filament & Blueprint

Dokumen ini adalah **satu-satunya sumber tasking** untuk pengembangan panelkit
dan generator Laragen. Isinya merangkum riset dokumentasi Filament (v3–v5) dan
Laravel Blueprint, audit kode panelkit, audit generator Laragen, dan audit UI
kit Inertia yang ada di aplikasi konsumen.

> Aturan emas: **panelkit tetap domain-netral.** Semua contoh di folder ini
> memakai domain netral (`blog`, `commerce`, `inventory`). Kosakata domain
> aplikasi konsumen dilarang masuk ke `.go`, `.md`, `.ts`, `.tsx` dan dijaga
> oleh `scripts/check-domain-leak.sh`.

---

## 1. Tiga lapis sistem

"Seperti Filament atau Blueprint" pada stack Go + Inertia React kita
dijabarkan menjadi tiga lapis yang terpisah jelas:

| Lapis | Lokasi | Peran | Pola Filament/Blueprint yang diambil |
|---|---|---|---|
| **Runtime schema/JSON** | `panelkit` (modul Go publik) | Resource builder, handler CRUD, **schema descriptor**, query/filter/sort, aksi, validasi, CSV, readiness | Resource + Table + Form + Action + Policy Filament; kontrak JSON, bukan Livewire |
| **Generator** | `laravel-go-app/internal/{spec,gen}` + `cmd/gen` (Laragen) | YAML → model, migrasi, factory, policy, handler, route, tes, halaman Inertia tipis | Blueprint `draft.yaml` + `make:filament-resource --generate` |
| **UI kit** | `laravel-go-app/resources/js/components/resource` (React 19 + Inertia 3 + Tailwind 4) | Renderer schema: tabel, form, detail, filter, aksi, dialog | Panel Filament (tabel/form/infolist/action/widget) |

Arah ketergantungan tetap satu arah:

```
aplikasi host (Laragen output + UI kit) → panelkit → go.laravel.com
```

Panelkit **tidak** mengimpor Laragen atau aplikasi host. Laragen **boleh**
menargetkan API panelkit, tetapi output generator yang berdiri sendiri tetap
memakai API asli `go.laravel.com` (sesuai AGENTS.md Laragen: *generate-time
magic, zero runtime magic*).

### Keputusan arsitektur yang sudah disepakati riset

1. **Schema-first, kontrak JSON.** Go menyusun descriptor; React generik
   merender. Jangan menyalin API PHP Filament 1:1.
2. **Keamanan tetap di server.** Visibility/opsi/aksi di schema hanya UX;
   setiap endpoint data, filter, aksi, dan relasi tetap menjalankan policy
   dan validasi.
3. **Generator memancarkan metadata + kode eksplisit**, bukan ratusan baris
   JSX per resource. Halaman React tetap *thin pages*.
4. **Safe regeneration:** `*_gen.go`/registry/TSX halaman boleh ditimpa;
   `hooks.go`, policy developer, dan UI kit tidak ditimpa.
5. **Setiap primitive baru panelkit wajib punya tes** (unit murni di root
   package; bila butuh DB, lewat `examples/blog` atau `examples/commerce`
   dengan harness yang disepakati).
6. **Jangan menebak API `go.laravel.com`.** Verifikasi signature di
   `~/go/pkg/mod/go.laravel.com@v0.7.0/docs` (atau volume Docker
   `laravel-go-app_go_cache`) sebelum menulis kode/ template.

---

## 2. Cara membaca checklist

Setiap task memakai ID stabil agar bisa dirujuk commit/PR:

- `PK-xxx` — panelkit runtime (`github.com/adptra01/panelkit`)
- `LG-xxx` — Laragen spec/gen/template
- `UI-xxx` — UI kit React/Inertia
- `DOC-xxx` — dokumentasi situs/README/docs
- `OPS-xxx` — CI, rilis, integrasi aplikasi

Status:

- `[x]` selesai dan terverifikasi
- `[~]` sebagian / fondasi sudah ada
- `[ ]` belum dikerjakan

Dokumen terkait:

- [01 — Paritas Fitur Filament](./01-filament-parity.md)
- [02 — Paritas Blueprint & Task Laragen](./02-blueprint-laragen.md)
- [03 — Backlog & Temuan Audit Panelkit](./03-panelkit-backlog.md)
- [04 — Roadmap Milestone & Urutan Task](./04-roadmap.md)
- [05 — Kontrak Schema JSON](./05-schema-contract.md)

---

## 3. Status increment saat ini (belum dirilis)

Tag publik terakhir: **v0.1.1** (hanya CRUD JSON + CSV + cursor + readiness +
codegen gate). Di `master` working tree sedang dikembangkan increment
**v0.2.0 — schema-driven admin foundation**:

| Area | Status | Bukti |
|---|---|---|
| Tipe schema `Column`, `FormField`, `Filter`, `ActionDef`, navigasi | `[x]` | `schema.go` |
| Endpoint `GET /meta` dan `GET /meta/{resource}` (terotorisasi policy) | `[x]` | `meta.go`, `package.go` |
| Query parser `sort`, `direction`, `filter[field][op]` + alias `gte/lte/neq/contains` | `[x]` | `query.go` |
| Penerapan filter/sort ke query builder (allowlist + konversi tipe) | `[x]` | `query_apply.go`, `handlers.go` |
| Validasi tulis required/panjang/pola/opsi/rentang + envelope `errors` | `[x]` | `validate.go` |
| Row action & bulk action bertipe generik + route | `[x]` | `actions.go`, `package.go` |
| Konversi tipe `float32/float64` | `[x]` | `handlers.go` |
| Proteksi kolom ReadOnly/Sensitive/PK meski allowlist eksplisit | `[x]` | `handlers.go` `writable()` |
| Cache field model thread-safe | `[x]` | `resource.go` |
| Validasi slug nama resource + nama reservasi `meta`/`codegen` | `[x]` | `resource.go` |
| Tes unit murni untuk semua di atas | `[x]` | `schema_query_test.go` |
| Gate domain-leak, `go vet`, `go test -race` | `[x]` | hijau lokal via Docker `golang:1.27-bookworm` |
| Tes HTTP+DB untuk handler/aksi/meta | `[ ]` | lihat `PK-210` |
| Dokumentasi situs untuk fitur baru | `[ ]` | `DOC-310` |
| Konsumsi schema oleh UI kit React | `[ ]` | `UI-401` |
| Rilis tag v0.2.0 + pin di aplikasi | `[ ]` | `OPS-501` |

**Cara verifikasi lokal (host tanpa Go):**

```bash
# panelkit
docker run --rm -v laravel-go-app_go_cache:/go \
  -v "$PWD":/src -w /src -e GOWORK=off -e GOPATH=/go \
  golang:1.27-bookworm sh -c 'gofmt -w . && go vet ./... && go test -race -count=1 ./...'
./scripts/check-domain-leak.sh
```

---

## 4. Prinsip pemotongan task

1. **Satu PR = satu unit kecil** yang bisa diverifikasi dengan tes/golden.
2. **Jangan ubah golden v1 secara diam-diam** di Laragen; update golden hanya
   untuk perubahan template yang memang disengaja dan review diff-nya.
3. **Setiap fitur UI punya kontrak JSON dulu**, lalu renderer React, lalu
   generator YAML.
4. **Fitur berat/berisiko tinggi** (relasi, upload, widget, notifikasi,
   evolusi migrasi) dikerjakan setelah fondasi M0–M5 hijau.
5. **Tidak ada kosakata domain konsumen** di panelkit; contoh pakai blog &
   commerce.

---
name: contract-sync
description: Menyelaraskan panelkit dengan rilis go.laravel.com beta — baca docs versi terkunci, verifikasi signature, jalankan ulang seluruh matriks tes.
---

# Contract Sync — panelkit

`go.laravel.com` masih `0.x`; signature dapat berubah antar rilis. Jangan
menebak API dari pengalaman dengan framework PHP atau versi lain.

## Prosedur

1. Catat versi terkunci di `go.mod` (`go.laravel.com vX.Y.Z`).
2. Baca dokumentasi Markdown yang terpasang di module cache, bukan web:

   ```bash
   MOD="$(go env GOMODCACHE)/go.laravel.com@vX.Y.Z"
   ls "$MOD/docs"
   grep -rn "<topik>" "$MOD/docs"
   ```

3. Untuk setiap API yang dipakai panelkit, verifikasi signature aktual:
   - `laravel.Package` / `Registrar`;
   - `routing.Router` (prefix, middleware, group, path value);
   - `web.Request`, `web.Response`, `web.JSON`, `web.Stream`, `web.Fail`;
   - `model.Query[T]`, `model.FromRoute[T]`, `model.Create/Update/Delete`;
   - `db.Transaction`, `db.Concurrent`, `db.Outside`, `db.Values`;
   - `auth.Authenticate`, `auth.User[T]`, `auth.Allow/Deny`;
   - `config.Config` untuk pembacaan environment.
4. Perbarui kode dan contoh; jangan tambahkan kompatibilitas berlapis kecuali
   benar-benar dibutuhkan.
5. Jalankan:

   ```bash
   ./scripts/check-domain-leak.sh
   go vet ./...
   go test -race ./...
   cd examples/blog && go test ./...   # jika contoh menjadi modul terpisah
   ```

6. Di host konsumen, naikkan versi panelkit lalu jalankan
   `go test -race ./...` untuk membuktikan tidak ada kontrak yang putus.

## Catatan

- Perilaku transaksi dalam tes yang memakai transaksi pembungkus
  (`RefreshDatabase`) berbeda dengan produksi; goroutine konkuren memakai
  `db.Concurrent(ctx)`, bukan context transaksi yang sama.
- Error not-found framework dipetakan dengan `db.IsNotFound`.

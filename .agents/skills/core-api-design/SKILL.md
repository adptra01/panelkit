---
name: core-api-design
description: Merancang primitive panelkit yang generik — klasifikasi tiga ember, immutable builder, validasi fail-fast, allowlist, hook, dan kontrak tes netral.
---

# Core API Design — panelkit

Gunakan skill ini saat menambah atau mengubah API publik package.

## 1. Klasifikasi dulu (tiga ember)

1. **Core primitive** — dibutuhkan hampir semua admin/CRUD lintas industri
   tanpa pengetahuan domain. Contoh: validasi skema, allowlist, optimistic
   lock generik, impor/ekspor CSV, readiness, paginasi kursor.
2. **Extension/hook** — pola interaksinya umum, keputusan isinya milik host.
   Contoh: `BeforeSave`, policy, aksi kustom dengan alasan, registry widget.
3. **Host responsibility** — aturan regulasi/protokol/UI transaksi khusus
   industri. Jangan masuk panelkit.

Jika butuh lebih dari satu kalimat untuk menjelaskan manfaat fitur di luar
satu aplikasi konsumen, turunkan ke ember 2 atau 3.

## 2. Pola package Laravel Go

- Package mengimplementasikan `Register(app *laravel.Registrar) error`.
- Semua resource divalidasi di `Register`; error menghentikan startup.
- Route grup memakai `auth.Authenticate{}`; prefix bisa dikonfigurasi host.
- Jangan pernah mengimpor paket host.

## 3. Kontrak resource

- Builder immutable: setiap method rantai menyalin resource dan slice
  internal sebelum mengubah.
- Satu resource = satu tabel = satu primary key tunggal (`int64`/`string`).
  Tolak composite key saat startup.
- Relasi `BelongsTo("name", "target")` dianggap valid jika kolom `name` atau
  `name_id` ada. Saat typo, error harus memuat nama relasi dan daftar
  alternatif yang valid.
- Allowlist create/update wajib merujuk kolom yang dideklarasikan.
- Field sensitif ditandai lewat JSON tag host; package tidak menebak.

## 4. Kontrak handler

Urutan di setiap aksi tulis:

1. otorisasi policy;
2. load model via `model.FromRoute` (ID fiktif → `404`);
3. cek read-only (`405`);
4. terapkan hanya kolom allowlist;
5. petakan error domain ke status HTTP yang tepat.

`Update` tidak boleh melakukan upsert saat ID tidak ditemukan.

## 5. Bukti lintas domain

Setiap primitive baru wajib:

- punya tes unit di package ini, dan
- dipakai dalam salah satu fixture `examples/blog` atau
  `examples/commerce`, dengan skenario yang masuk akal di domain tersebut.

## 6. Verifikasi

```bash
./scripts/check-domain-leak.sh
go vet ./...
go test -race ./...
```

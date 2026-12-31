# Arsitektur panelkit

Dokumen ini menjelaskan batas tanggung jawab package. Tujuannya satu:
panelkit tetap kecil, netral industri, dan bisa dipakai oleh blog, toko
online, SaaS, ERP, maupun internal tool.

## Tiga ember keputusan

Sebelum menulis satu baris kode untuk permintaan fitur baru, klasifikasikan
ke salah satu ember berikut.

### Ember 1 — Core panelkit

Primitive yang dibutuhkan hampir semua aplikasi CRUD/admin lintas industri,
tanpa pengetahuan domain khusus.

Contoh yang sudah ada:

- validasi deklarasi resource saat startup (kolom, primary key tunggal,
  relasi, allowlist);
- builder immutable (setiap rantai mengembalikan salinan);
- allowlist field create/update;
- handler CRUD JSON dengan urutan otorisasi → lookup → aturan read-only;
- impor CSV dengan satu SAVEPOINT per baris;
- ekspor CSV streaming berkonstanta memori;
- probe readiness database + migrasi;
- rute scaffolding yang hanya aktif di lingkungan pengembangan.

Kandidat berikutnya yang bersifat generik:

- optimistic lock kolom `version` → `409 Conflict`;
- idempotency-key helper untuk endpoint tulis;
- hook audit generik (actor, aksi, before/after yang sudah diredaksi).

### Cursor dan proteksi field

Cursor pagination sudah termasuk primitive inti (lihat bagian paginasi kursor
di situs dokumentasi), bukan lagi kandidat backlog. `ReadOnly` dan `Sensitive`
selalu memblokir penulisan melalui allowlist eksplisit; keduanya tidak bisa
"meloloskan" kolom seperti pada v0.1.1.

### Keputusan mounting web vs API

Package saat ini dimount melalui `Registrar.Web`, sehingga route admin memakai
session dan validasi CSRF dari stack web. Untuk klien JSON stateless, host
dapat memasang route pada group API/token auth atau menambahkan adapter mount
tersendiri; proteksi `ReadOnly`/`Sensitive`/primary key tetap berlaku di
`writable()` apa pun mode mounting-nya.

### Batasan primary key kustom

Primary key harus tunggal (int64 atau string); composite key ditolak saat
startup. Route HTTP tetap memakai parameter `{id}` sebagai nama parameter,
tetapi nilai tersebut dicocokkan dengan kolom primary key yang dideklarasikan
lewat `PrimaryKey("field_name")` melalui query `WhereEq`. Dengan demikian PK
boleh bukan kolom `id` tanpa mengubah bentuk route.

### Batasan writable() dan primary key

Fungsi `writable("create")` dan `writable("update")` selalu memblokir kolom
`ReadOnly`, `Sensitive`, dan primary key, meskipun nama kolom tersebut ada di
dalam allowlist eksplisit. Ini adalah perbaikan keamanan dari v0.1.1 di mana
allowlist bisa "meloloskan" kolom terproteksi.

Filter `writable()` dievaluasi dari deklarasi resource, bukan dari data
request. Primary key diblokir secara konsisten di seluruh aksi tulis CRUD.
### Ember 2 — Extension / Hook API

Pola interaksinya umum, tetapi aturan keputusannya selalu milik aplikasi
host. panelkit menyediakan titik kait, bukan isinya.

Contoh pola generik:

- `BeforeCreate` / `BeforeSave` / `BeforeDelete`;
- policy `func(ctx, action, resource) error`;
- aksi kustom dengan konfirmasi dan alasan wajib;
- registry field/widget kustom di sisi klien;
- validator baris impor yang bisa menolak baris berdasarkan aturan host.

Aturan praktis: jika implementasinya butuh tabel atau istilah khusus satu
industri, yang masuk core hanyalah kontrak hook-nya.

### Ember 3 — Tetap di host

Berisi aturan regulasi, protokol eksternal, atau UI transaksi khusus
industri. Jangan pernah masuk panelkit, termasuk sebagai "contoh".

Contoh jenis yang termasuk ember ini:

- algoritma alokasi stok kedaluwarsa multi-batch;
- skor risiko klinis;
- mesin status dokumen keuangan yang spesifik;
- adapter protokol pemerintah/asuransi;
- papan operasional dan dokumen cetak khusus industri.

Jika sebuah usulan butuh lebih dari satu kalimat untuk menjelaskan manfaatnya
di luar satu aplikasi konsumen, lempar ke Ember 2 atau Ember 3.

## Arah ketergantungan

```
host application  →  panelkit  →  go.laravel.com
```

panelkit tidak boleh mengimpor paket host. Host boleh membungkus API
panelkit dengan handler, policy, dan engine domain-nya sendiri.

## Kontrak stabil

- Builder bersifat immutable; jangan simpan state request pada singleton
  resource.
- Satu resource memetakan satu tabel dengan satu primary key. Composite key
  ditolak saat startup.
- `Update`/`Destroy` pada ID yang tidak ada menghasilkan `404`, bukan
  upsert diam-diam.
- Field sensitif tidak pernah otomatis diekspos; host mengatur JSON tag dan
  allowlist.
- Perilaku yang berubah harus dicerminkan oleh tes di `examples/blog` atau
  `examples/commerce`.

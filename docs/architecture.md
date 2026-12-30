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
- paginasi kursor untuk daftar besar;
- hook audit generik (actor, aksi, before/after yang sudah diredaksi).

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

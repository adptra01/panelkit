# AGENTS.md — panelkit

## Identitas Proyek

`panelkit` adalah package panel admin/CRUD reusable bergaya Filament untuk
Laravel Go (`go.laravel.com`). Proyek ini **bukan** aplikasi bisnis atau
industri tertentu; ia adalah runtime netral yang dikonsumsi oleh aplikasi
host.

## Aturan Keras

1. Dilarang menulis nama entitas, komentar, contoh, atau kosakata domain
   aplikasi konsumen mana pun di repo ini. Daftar kata terlarang yang
   berlaku dan regex-nya ada di `scripts/check-domain-leak.sh`.
2. Sebelum menambah fitur ke core, klasifikasikan ke **Core Primitive**,
   **Extension Hook**, atau **Host Responsibility** (lihat
   `docs/architecture.md`). Jika ragu, sediakan hook/interface — jangan
   masukkan logika bisnis.
3. Setiap fitur/primitive baru wajib dibuktikan dengan minimal satu tes di
   `examples/blog` atau `examples/commerce`, dan kompatibel dengan SQLite
   maupun PostgreSQL.
4. Seluruh builder wajib immutable (clone-on-chain); dilarang menyimpan
   mutable request state pada singleton resource.
5. Jangan memodifikasi atau mengandalkan API privat `go.laravel.com` yang
   belum stabil. Verifikasi signature aktual di dokumentasi Markdown modul
   versi yang terpasang sebelum menulis kode.
6. Jangan menambahkan `replace` lokal yang menunjuk ke aplikasi konsumen di
   `go.mod` panelkit. Arah ketergantungan hanya host → panelkit.
7. Sebelum selesai, jalankan:

   ```bash
   ./scripts/check-domain-leak.sh
   go vet ./...
   go test -race ./...
   ```

## Gaya

- Go idiomatik, eksplisit, tanpa magic reflection di luar runtime builder
  yang memang reflektif.
- Komentar menjelaskan *mengapa*, bukan menerjemahkan kode.
- Jaga agar inti package tetap kecil: lebih baik hook yang bersih daripada
  primitive yang mengandung asumsi satu industri.

## Skill Tersedia

- `.agents/skills/core-api-design/SKILL.md` — checklist tiga ember, pola
  package, validasi fail-fast, immutable builder, allowlist, hook.
- `.agents/skills/contract-sync/SKILL.md` — prosedur aman saat versi
  `go.laravel.com` naik.

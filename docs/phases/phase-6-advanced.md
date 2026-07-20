# Fase 6 — Fitur Lanjutan

**Tujuan:** Melengkapi CMS jadi produk utuh: versioning penuh, media, relasi kompleks, GraphQL, dan sistem plugin. Kerjakan sesuai prioritas kebutuhan nyata, tidak harus semua sekaligus.

---

## 6.1 Versioning & Draft/Publish penuh
- [ ] Riwayat versi lengkap per entri (data sudah direkam sejak Fase 2).
- [ ] Endpoint list versi + revert:
  ```
  GET  /admin/entries/:contentType/:id/versions
  POST /admin/entries/:contentType/:id/revert/:versionId
  ```
- [ ] Draft/publish workflow: draft tidak muncul di Delivery API.
- [ ] (Opsional) approval workflow sederhana: draft → review → published.

## 6.2 Media Library
- [ ] Upload file (gambar/dokumen) ke storage (lokal dulu, S3-compatible kemudian).
- [ ] Tabel `media` (id, filename, mime, size, url, metadata).
- [ ] Field tipe `media` mereferensikan id media.
- [ ] (Peringatan: media selalu lebih rumit dari dugaan — thumbnail, validasi mime, ukuran maksimum, orphan cleanup.)

## 6.3 Relasi lanjutan
- [ ] Many-to-many via `entry_relations` (sudah ada fondasinya).
- [ ] Relasi dua arah (reverse lookup): "product ini ada di kategori apa saja".
- [ ] Nested populate (populate relasi dari relasi) dengan batas kedalaman.

## 6.4 GraphQL
- [ ] Generate skema GraphQL dari meta layer (mirror dari REST).
- [ ] Resolver generik yang membaca definisi content-type.
- [ ] (Hanya kalau ada kebutuhan nyata. REST dulu yang matang.)

## 6.5 Sistem plugin / hooks
- [ ] Hook lifecycle: `beforeCreate`, `afterCreate`, `beforeUpdate`, dst.
- [ ] Mekanisme registrasi hook per content-type.
- [ ] (Ini yang bikin "full custom" benar-benar tercapai — extensibility tanpa menyentuh core.)

## 6.6 Kualitas produksi
- [ ] Rate limiting di Delivery API.
- [ ] Caching layer (Redis) untuk konten yang sering diakses.
- [ ] Webhook: kirim notifikasi ke URL eksternal saat konten berubah.
- [ ] Audit log: siapa mengubah apa, kapan.

---

## Prinsip

- Fase ini bukan checklist wajib berurutan — pilih sesuai kebutuhan pengguna nyata.
- Setiap fitur di sini tetap tunduk pada aturan arsitektur di CLAUDE.md.
- Jangan menambah GraphQL/plugin sebelum REST + admin UI benar-benar solid dan dipakai orang.

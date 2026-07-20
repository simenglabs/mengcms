# MengCMS — Backlog / TODO

Kumpulan pekerjaan yang **sengaja ditunda** (bukan bug). Sumber: penanda `ponytail:`
di kode + keputusan per-fase. Urut kasar dari yang paling berdampak.

## Fase 6 — fitur lanjutan yang belum diambil
- [ ] **Reverse lookup relasi** — "produk ini ada di kategori apa saja" (query balik `entry_relations`).
- [ ] **Nested populate** (populate relasi dari relasi) dengan batas kedalaman.
- [ ] **Filter relasi di Delivery** — `filter[relField]=id` butuh JOIN ke junction (sekarang di-skip diam-diam).
- [ ] **GraphQL** — generate dari meta layer. *Hanya* setelah REST + UI dipakai orang nyata.
- [ ] **Plugin / lifecycle hooks** (`beforeCreate`, `afterUpdate`, …) per content-type.
- [ ] **Kualitas produksi**: rate limiting (Delivery), cache Redis, webhook on-change, audit log.

## Media (6.2 — dasar sudah jalan)
- [ ] Thumbnail / resize gambar.
- [ ] Orphan cleanup terjadwal (sekarang hanya rollback saat gagal tulis).
- [ ] Storage S3-compatible (di balik `media.Repository`/service — swap tanpa ubah pemanggil).
- [ ] UI "pilih dari pustaka" (sekarang baru upload + preview).
- [ ] `media.MaxSize` per-field-config (kini fixed 10 MiB) — `internal/media/media.go`.

## Versioning (6.1 — dasar sudah jalan)
- [ ] Snapshot **relasi** juga (kini revert memulihkan data skalar + status saja).
- [ ] (Opsional) approval workflow draft → review → published.

## Permission (Fase 5)
- [ ] `row_filter` generik (kolom/data-field arbitrer). Kini hanya `created_by=$currentUser`.
- [ ] Field tak-boleh-update: pertimbangkan **tolak (422)** vs perilaku sekarang (di-drop diam-diam).

## Performa / arsitektur (penanda `ponytail:`)
- [ ] Cache schema **flush-all on write** → eviction per-slug bila tulis schema jadi sering — `internal/schema/service.go`.
- [ ] Delivery **Cache-Control placeholder 30s** → ETag / revalidation saat CDN dipasang — `internal/delivery/handler.go`.
- [ ] Validasi target relasi hanya lewat **FK** (23503) — belum cek content-type target benar.
- [ ] Delivery: override lihat draft via param (kini published-only mutlak).
- [ ] Optimasi per-content-type ke **tabel fisik** di balik `EntryRepository` bila ada yang hot (aturan #1).

## Admin UI
- [ ] Rich text editor sungguhan untuk tipe `richtext` (kini `<textarea>`).
- [ ] Tampilkan user aktif di sidebar; dark mode. (logout ✅, sidebar ✅)
- [ ] **Bug:** auto-derive key dari label di builder membeku setelah huruf pertama
      (`d.key || autoKey` hanya isi saat key kosong) — perlu flag "key diedit manual".
- [ ] Terapkan heading dua-warna + kartu Leaso ke halaman builder/entri/peran (kini baru hub + login).
- [ ] Ganti nama Go module `github.com/aegis/gocms` → `.../mengcms` (churn import — pisah PR).

## Testing (lihat juga bagian bawah rangkuman)
- [ ] **E2E browser** alur penuh (builder → isi → publish → Delivery) — belum pernah dijalankan.
- [ ] Perluas unit test Go (kini: validator, enforcer, schema service). Tambah: content service (permission/row-filter), media, delivery populate.
- [ ] Test integrasi dengan Postgres (mis. testcontainers / DB throwaway) di CI.

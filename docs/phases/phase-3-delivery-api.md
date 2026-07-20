# Fase 3 — Delivery API (Auto-Generated, Read-Only)

**Tujuan:** Frontend publik bisa mengambil konten yang sudah dipublish lewat API read-only yang cepat dan bisa di-cache. Endpoint di-generate dari schema.

**Selesai bila:** `GET /api/product?filter[status]=published` mengembalikan daftar product terpublish, dengan relasi bisa di-populate, dan endpoint ini terpisah dari Management API.

---

## Task

### 3.1 Router terpisah
- [ ] Delivery API punya prefix/port sendiri (`/api/...`), terpisah dari `/admin`.
- [ ] Read-only: hanya GET. Tidak ada mutasi di sini.
- [ ] Middleware caching-friendly (ETag / Cache-Control) — siapkan hook-nya.

### 3.2 Handler generik delivery
- [ ] `internal/delivery/handler.go`:
  ```
  GET /api/:contentType
  GET /api/:contentType/:idOrSlug
  ```
- [ ] Baca schema dari cache untuk tahu field & relasi.
- [ ] Default hanya kembalikan entri `status = published` (kecuali diminta lain via param, jika diizinkan).

### 3.3 Query params
- [ ] `filter[field]=value` → diterjemahkan ke WHERE (gunakan JSONB path untuk field custom, kolom untuk field sistem).
- [ ] `sort=field` / `sort=-field` (descending).
- [ ] `page` & `pageSize` (default aman, batas maksimum).
- [ ] `populate=relationField` → resolve relasi dari `entry_relations`.

### 3.4 Populate relasi (hindari N+1)
- [ ] Saat `populate`, ambil semua related id sekaligus, lalu satu query batch untuk entri terkait. JANGAN loop query per item.

### 3.5 Bentuk response
- [ ] Response konsisten: `{ data: [...], meta: { page, pageSize, total } }`.
- [ ] Field JSONB di-flatten ke object entri yang rapi, bukan `{data: {...}}` mentah.

### 3.6 Verifikasi
- [ ] Bikin 3 product, publish 2. `GET /api/product` → hanya 2.
- [ ] Filter by field custom (misal `filter[category]=x`) → benar.
- [ ] Sort & pagination → benar.
- [ ] Populate relasi → related entry muncul, tanpa N+1 (cek jumlah query).

---

## Catatan

- Delivery API adalah yang paling banyak menerima traffic. Prioritaskan kecepatan & cacheability.
- Field sistem (`status`, `created_at`, `slug` generated) difilter via kolom asli (cepat). Field custom via JSONB (`data->>'field'`), didukung GIN index.
- Belum perlu auth di delivery untuk konten publik. Bila nanti butuh konten terproteksi, itu ekstensi, bukan default.

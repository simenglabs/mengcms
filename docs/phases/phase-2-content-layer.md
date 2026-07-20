# Fase 2 — Content Layer + Validasi Dinamis

**Tujuan:** User bisa membuat entri konten untuk content-type yang sudah didefinisikan, dengan validasi yang dibaca dari schema saat runtime. Satu handler generik melayani semua content-type.

**Selesai bila:** Bisa menyimpan sebuah "product" dengan title & price, validasi menolak payload yang salah, dan entri tersimpan di `entries.data` (JSONB).

---

## Task

### 2.1 Migration content
- [ ] Migration untuk `entries` (dengan generated column `slug`), `entry_relations`, `entry_versions`.
- [ ] Index: `(content_type_id, status)`, GIN pada `data`, `(content_type_id, slug)`.

### 2.2 Model
- [ ] `internal/content/model.go`: struct `Entry` dengan `Data map[string]any`, `Status`, timestamps.
- [ ] Struct `Query` untuk filter/sort/pagination.

### 2.3 Repository
- [ ] Interface `EntryRepository` (lihat CLAUDE.md — semua akses lewat sini):
  - `Create`, `GetByID`, `List(ctID, Query)`, `Update`, `Delete`
- [ ] Implementasi Postgres. `List` WAJIB selalu filter `content_type_id`.
- [ ] Simpan relasi ke `entry_relations`, BUKAN ke JSONB (aturan #2).

### 2.4 Validator dinamis
- [ ] `internal/content/validator.go`: fungsi `Validate(fields, payload) []ValidationError`.
- [ ] Cek `required` lewat keberadaan key, bukan nilai zero.
- [ ] Per tipe: number (min/max, harus angka), string (regex, panjang), boolean, dropdown (nilai harus di opsi), relation (target valid).
- [ ] Kembalikan SEMUA error sekaligus, bukan berhenti di error pertama.

### 2.5 Handler generik
- [ ] Di `internal/admin/handler.go`:
  ```
  POST   /admin/entries/:contentType
  GET    /admin/entries/:contentType
  GET    /admin/entries/:contentType/:id
  PATCH  /admin/entries/:contentType/:id
  DELETE /admin/entries/:contentType/:id
  ```
- [ ] Alur: ambil schema (dari cache) → parse payload ke `map[string]any` dengan `UseNumber()` → validasi → pisah skalar vs relasi → simpan.
- [ ] TIDAK ADA kode khusus per content-type. Satu handler, semua tipe.

### 2.6 Versioning dasar
- [ ] Setiap `Update` menulis snapshot lama ke `entry_versions` sebelum menimpa.
- [ ] (Fitur revert menyusul di Fase 6, tapi datanya direkam mulai sekarang.)

### 2.7 Verifikasi
- [ ] Simpan product valid → 201, ada di DB.
- [ ] Simpan product tanpa title (required) → 422 dengan pesan jelas.
- [ ] Simpan price negatif → 422.
- [ ] List products → hanya product, tidak tercampur content-type lain.
- [ ] Update product → versi lama masuk `entry_versions`.

---

## Jebakan yang harus dihindari

- **`map[string]any` + JSON:** angka jadi float64 default. Gunakan `json.Decoder` + `UseNumber()`. Bedakan absent vs null lewat cek key.
- **Relasi:** jangan tergoda menyimpan `[]id` di JSONB. Pakai `entry_relations`.
- **List tanpa filter content_type:** setiap query entries harus difilter. Jangan pernah `SELECT * FROM entries` polos.

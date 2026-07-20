# Fase 1 — Meta Layer (Schema Builder API)

**Tujuan:** User bisa membuat content-type dan menambah field ke dalamnya, lewat API. Ini otak builder. Belum ada UI — test via curl/Postman.

**Selesai bila:** Bisa bikin content-type "product", tambah field "title" (string) dan "price" (number), lalu ambil kembali definisinya lewat API.

---

## Task

### 1.1 Migration schema meta
- [ ] Migration untuk tabel `content_types` dan `fields` (lihat DDL di `docs/reference/schema.sql`).
- [ ] Index & unique constraint (`content_types.slug` unik; `fields` unik per `(content_type_id, key)`).

### 1.2 Model
- [ ] `internal/schema/model.go`: struct `ContentType` dan `Field`.
- [ ] `Field` punya: `Key`, `Label`, `Type`, `Config` (map/json.RawMessage), `Validation` (struct), `SortOrder`.
- [ ] Enum tipe field sebagai konstanta: `string|number|richtext|boolean|relation|media|dropdown|json`.

### 1.3 Repository
- [ ] `internal/schema/repository.go`: definisikan interface `SchemaRepository`.
  - `CreateContentType`, `GetContentTypeBySlug`, `ListContentTypes`, `UpdateContentType`
  - `CreateField`, `UpdateField`, `DeleteField`, `ReorderFields`
- [ ] Implementasi Postgres. Field diambil bersama content-type-nya (join / query terpisah).

### 1.4 Service
- [ ] `internal/schema/service.go`: validasi aturan bisnis.
  - Slug harus unik & format valid (huruf kecil, tanpa spasi).
  - `key` field tidak boleh bentrok dengan kata reserved (`id`, `status`, `created_at`, dll).
  - Tipe field harus salah satu enum yang valid.
  - Field relasi wajib punya `config.target` (content-type tujuan).

### 1.5 Schema cache
- [ ] Buat cache in-memory untuk definisi content-type + field.
- [ ] Invalidate cache saat content-type/field diubah.
- [ ] (Ini fondasi performa — lihat CLAUDE.md aturan #5.)

### 1.6 Handler (Management API)
- [ ] `internal/admin/handler.go`, route di bawah `/admin`:
  ```
  POST   /admin/content-types
  GET    /admin/content-types
  GET    /admin/content-types/:slug
  PATCH  /admin/content-types/:slug
  POST   /admin/content-types/:slug/fields
  PATCH  /admin/fields/:id
  DELETE /admin/fields/:id
  PATCH  /admin/content-types/:slug/fields/reorder
  ```

### 1.7 Verifikasi (skenario end-to-end)
- [ ] Bikin content-type "product".
- [ ] Tambah field "title" (string, required) dan "price" (number, min 0).
- [ ] GET definisi → field lengkap & urut.
- [ ] Coba bikin content-type dengan slug duplikat → ditolak.
- [ ] Coba field dengan tipe ngawur → ditolak.

---

## Contoh request

Bikin field:
```json
POST /admin/content-types/product/fields
{
  "key": "price",
  "label": "Harga",
  "type": "number",
  "validation": { "required": true, "min": 0 },
  "config": { "prefix": "Rp", "step": 100 }
}
```

## Catatan

- Belum perlu permission di sini (Fase 5). Tapi jangan bikin desain yang menyulitkan penambahannya nanti.
- Cache harus benar SEKARANG, karena Fase 2 & 3 bergantung padanya.

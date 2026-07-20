# Fase 5 — Permission Granular (ala Directus)

**Tujuan:** Kontrol akses sampai level field dan baris, disimpan sebagai data (JSONB) dan di-enforce di layer yang benar. Editor bisa dibatasi content-type mana yang boleh disentuh, field mana yang terlihat, baris mana yang boleh diakses.

**Selesai bila:** Role "editor" bisa melihat product tapi tidak field `cost_price`, tidak bisa menghapus, dan hanya melihat baris miliknya sendiri.

---

## Task

### 5.1 Auth dasar
- [ ] Login endpoint, JWT (`golang-jwt/jwt/v5`).
- [ ] Middleware yang mengekstrak user + role dari token ke context.
- [ ] Tabel `users` dan `roles` (rules disimpan JSONB).

### 5.2 Struktur rule
- [ ] Rule per role, format:
  ```json
  {
    "product": {
      "create": true, "read": true, "update": true, "delete": false,
      "field_permissions": { "cost_price": { "read": false, "update": false } },
      "row_filter": { "created_by": "$currentUser" }
    }
  }
  ```

### 5.3 Enforcer — level action
- [ ] `internal/permission/enforcer.go`: `Can(role, ctSlug, action) bool`.
- [ ] Middleware `RequireAction(action)` untuk route management.

### 5.4 Enforcer — level field
- [ ] `FilterReadFields(role, ctSlug, data)` → buang field yang tak boleh dibaca sebelum kirim response.
- [ ] Saat menulis: tolak/abaikan field yang tak boleh di-update.

### 5.5 Enforcer — level row (KRITIS, mudah salah)
- [ ] `row_filter` diterjemahkan jadi WHERE clause, DIINJEKSIKAN ke `EntryRepository.List`.
- [ ] JANGAN saring di memori setelah query. Tarik hanya baris yang boleh dari DB.
- [ ] Dukung placeholder seperti `$currentUser` yang di-resolve dari context.

### 5.6 Enforce di layer service/repository
- [ ] Pengecekan permission TIDAK cuma di handler. Service layer juga cek.
- [ ] Alasan: kode internal yang memanggil service langsung tidak boleh bisa melewati permission.

### 5.7 Admin UI untuk role
- [ ] Halaman kelola role: centang CRUD per content-type, atur field yang disembunyikan.
- [ ] (Bisa versi sederhana dulu; yang penting backend-nya kuat.)

### 5.8 Verifikasi
- [ ] Role editor: GET product → `cost_price` tidak muncul.
- [ ] Role editor: DELETE product → 403.
- [ ] Role editor dengan row_filter: hanya lihat baris miliknya (cek di level query, bukan hasil).
- [ ] Panggil service langsung tanpa lewat handler → permission tetap ter-enforce.

---

## Bug keamanan #1 yang harus dihindari

Menyaring row filter di memori (`for range hasil { if boleh }`) = tetap menarik semua baris dari DB. Ini boros DAN bocor lewat count/pagination (total menunjukkan baris yang seharusnya tak terlihat). Row filter WAJIB jadi WHERE clause.

# Fase 0 — Setup Proyek & Fondasi

**Tujuan:** Punya kerangka proyek Go yang jalan, terhubung ke Postgres, dengan tooling migration siap. Belum ada fitur CMS — ini pondasi.

**Selesai bila:** `go run ./cmd/server` menyala, health-check `GET /health` mengembalikan 200, dan migration bisa dijalankan.

---

## Task

### 0.1 Inisialisasi proyek
- [ ] `go mod init github.com/<kamu>/gocms`
- [ ] Buat struktur folder sesuai CLAUDE.md bagian 4:
  ```
  cmd/server/
  internal/{schema,content,relation,permission,delivery,admin,platform}/
  internal/platform/{database,httpx}/
  migrations/
  ```
- [ ] Buat `.gitignore` (binary, `.env`, `node_modules` nanti untuk UI).

### 0.2 Konfigurasi
- [ ] Buat `internal/platform/config` yang membaca env: `DATABASE_URL`, `PORT`, `JWT_SECRET`.
- [ ] Sediakan `.env.example`.

### 0.3 Koneksi database
- [ ] Setup pool `pgx` di `internal/platform/database`.
- [ ] Fungsi `Connect(ctx, url)` yang mengembalikan pool + error yang ter-wrap.
- [ ] Ping DB saat startup; gagal ping = server tidak boleh menyala.

### 0.4 Migration tooling
- [ ] Pasang `golang-migrate` (CLI atau library).
- [ ] Buat migration pertama `000001_init.up.sql` / `.down.sql` (boleh kosong dulu / extension `pgcrypto` untuk `gen_random_uuid`).
- [ ] Dokumentasikan cara run migration di README.

### 0.5 HTTP server & helper
- [ ] Setup router chi di `cmd/server/main.go`.
- [ ] Endpoint `GET /health` → `{"status":"ok"}`.
- [ ] Buat `internal/platform/httpx`: helper `JSON(w, status, data)`, `Error(w, status, msg)`, `ValidationError(w, errs)`.
- [ ] Middleware dasar: logger, recoverer, request-id.

### 0.6 Verifikasi
- [ ] Server nyala, `/health` OK.
- [ ] Migration up & down berjalan tanpa error.

---

## Catatan

- Jangan pasang ORM. `pgx` langsung atau `sqlc`.
- Pisahkan wiring dependency (di `main.go`) dari logika (di `internal/`). `main.go` cuma merakit.
- Belum perlu auth di fase ini, tapi siapkan tempatnya (`internal/platform/httpx` middleware).

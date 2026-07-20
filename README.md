<div align="center">

<img src="admin/app/icon.svg" width="72" height="72" alt="MengCMS" />

# MengCMS

**Bikin dan kelola isi website-mu sendiri — tanpa perlu ngoding.**

Susun struktur konten lewat tampilan visual, isi kontennya, lalu sajikan ke website
atau aplikasi apa pun lewat API otomatis.

`Fase 1` · masih terus dikembangkan · dibuat oleh **[MengLabs](https://menglabs.id)**

</div>

---

## Apa itu MengCMS?

MengCMS adalah **tempat mengatur isi (konten) website** — seperti artikel, produk,
halaman, atau apa pun yang kamu mau.

Bedanya dengan yang lain: **kamu yang menentukan bentuk kontennya sendiri**. Mau
artikel punya judul, gambar sampul, dan penulis? Tinggal tarik-taruh field yang
dibutuhkan. Semua lewat tampilan visual — **tidak perlu menyentuh kode atau
database.**

Setelah kontennya diisi, MengCMS otomatis menyediakan **alamat API** supaya isi
tersebut bisa ditampilkan di website, aplikasi HP, atau di mana saja.

---

## Tampilan

| Kelola jenis konten | Isi konten |
|---|---|
| ![Kelola content-type](docs/screenshots/content-types.png) | ![Editor konten](docs/screenshots/entry-editor.png) |

| Perancang struktur (tarik-taruh) | Pustaka media |
|---|---|
| ![Perancang struktur](docs/screenshots/structure-builder.png) | ![Pustaka media](docs/screenshots/media-library.png) |

| Dokumentasi API + uji langsung | Konfirmasi yang rapi |
|---|---|
| ![Dokumentasi API](docs/screenshots/documentation.png) | ![Dialog konfirmasi](docs/screenshots/confirm-dialog.png) |

<div align="center">

![Halaman masuk](docs/screenshots/login.png)

</div>

---

## Yang bisa dilakukan

- 🧱 **Perancang konten visual** — buat jenis konten (misalnya *Artikel*, *Produk*)
  dan tambah field-nya dengan tarik-taruh. Atur juga tata letak: satu baris bisa
  berisi 1–3 field, cukup dengan menyeret satu field ke sebelah field lain.
- ✍️ **Editor teks kaya** — tulis dengan format tebal, miring, daftar, tautan, dan
  sisipkan gambar langsung dari pustaka media.
- 🖼️ **Media otomatis diringankan** — setiap gambar yang diunggah otomatis dibuat
  3 ukuran (kecil, sedang, besar) supaya halaman pengunjung tetap ringan. Unggah
  cukup dengan tarik-taruh.
- 👥 **Pengguna & peran** — undang anggota tim, atur siapa boleh melihat/mengubah
  apa, sampai ke level per-field.
- 🔌 **API otomatis + coba langsung** — setiap jenis konten langsung punya API.
  Halaman dokumentasi menyediakan contoh dan tombol **uji langsung** beserta
  perintah `curl` dan hasilnya.
- 🔑 **Token API** — bagikan akses baca yang aman untuk konten yang butuh login.
- 🌗 **Mode terang/gelap** dan **dua bahasa** (Inggris/Indonesia) untuk panel admin.
- 🎨 **Branding sendiri** — ganti nama dan logo platform lewat menu Pengaturan.

---

## Cara memasang (Docker Compose)

Cara paling mudah — cukup satu perintah. Kamu hanya perlu **[Docker
Desktop](https://www.docker.com/products/docker-desktop/)** terpasang.

**1. Ambil kodenya**

```bash
git clone https://github.com/menglabs/mengcms.git
cd mengcms
```

**2. Jalankan semuanya**

```bash
docker compose up -d
```

Perintah ini menyalakan tiga bagian sekaligus: database, mesin backend, dan panel
admin. Tunggu sebentar saat pertama kali (mengunduh & menyiapkan).

**3. Buka panel admin**

Buka **<http://localhost:3000>** di browser. Karena masih kosong, kamu akan
diminta **membuat akun pertama** — akun ini otomatis menjadi **super admin**.

Selesai. 🎉

> **Alamat lainnya:** API publik ada di `http://localhost:8081/api`, dan API admin
> di `http://localhost:8080`.

**Menghentikan / menyalakan lagi:**

```bash
docker compose down     # matikan (data tetap aman)
docker compose up -d    # nyalakan lagi
```

> ⚠️ Untuk penggunaan produksi (server sungguhan), ganti `JWT_SECRET` dan kata
> sandi database di `docker-compose.yml` dengan nilai rahasia milikmu.

---

## Langkah pertama sesudah masuk

1. **Buat jenis konten** — klik *Kelola content-type* → beri nama (mis. "Artikel").
2. **Tambah field** — buka *Structure*, tarik field yang dibutuhkan (Teks, Gambar,
   Teks Kaya, dll.) ke kanvas.
3. **Isi konten** — buka *Entries* → *Entri baru*, isi, lalu **Publish**.
4. **Ambil datanya** — buka *Documentation* untuk melihat alamat API dan mencobanya
   langsung.

---

## Untuk yang teknis

- **Backend:** Go (chi, pgx) · **Database:** PostgreSQL (JSONB) · **Admin UI:**
  Next.js + Tailwind + DaisyUI · **Editor:** Quill.
- Dua API terpisah: **Management** (`:8080`, butuh login) dan **Delivery**
  (`:8081`, publik & bisa di-cache).
- Menjalankan tanpa Docker: lihat `.env.example`, siapkan PostgreSQL, lalu
  `go run ./cmd/server migrate up` dan `go run ./cmd/server`; panel admin di
  `admin/` (`pnpm install && pnpm dev`).

---

## Status & rencana

Ini masih **Fase 1** dan akan **terus dikembangkan**. Fondasinya sudah jalan:
perancang konten, editor, media, peran & pengguna, dan API. Ke depan: versioning
konten yang lebih dalam, relasi lanjutan, plugin, dan lainnya.

---

<div align="center">

Dibuat dengan ❤️ oleh **[MengLabs](https://menglabs.id)**

</div>

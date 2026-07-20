# Fase 4 — Admin UI (Field Builder Visual)

**Tujuan:** User non-teknis bisa membangun content-type dan mengisi konten lewat antarmuka visual drag-drop. INI FASE TERPENTING & TERBERAT — 60% nilai produk ada di sini.

**Selesai bila:** User bisa drag field ke canvas, mengaturnya, menyimpan schema, lalu mengisi entri lewat form yang di-generate otomatis dari schema itu.

---

## Prinsip inti

**UI di-render DARI schema, bukan di-hardcode.** Ini disebut schema-driven form. Menambah tipe field baru = daftarkan satu komponen di registry, bukan menulis ulang form.

---

## Task

### 4.1 Setup SPA
- [ ] React + Vite, folder terpisah dari backend Go.
- [ ] API client yang bicara ke Management API (`/admin/...`).
- [ ] Routing dasar: daftar content-type, editor content-type, daftar entri, editor entri.

### 4.2 Component registry
- [ ] Peta `type → komponen`:
  ```
  { string: TextInput, number: NumberInput, richtext: RichEditor,
    boolean: Toggle, relation: RelationPicker, media: MediaPicker,
    dropdown: SelectInput }
  ```
- [ ] Setiap komponen menerima `field` (definisi) + `value` + `onChange` yang seragam.
- [ ] Mulai dengan HANYA `TextInput` (vertical slice). Tipe lain menyusul.

### 4.3 Content-type builder (3 panel)
- [ ] **Palette (kiri):** daftar tipe field yang bisa di-drag.
- [ ] **Canvas (tengah):** susunan field content-type; drag untuk reorder, klik untuk pilih.
- [ ] **Config panel (kanan):** pengaturan field terpilih (label, required, validasi).
- [ ] Drag-drop pakai `dnd-kit`.
- [ ] Drop field baru → `POST /admin/content-types/:slug/fields`.
- [ ] Reorder → `PATCH .../fields/reorder`.

### 4.4 Entry editor (form dinamis)
- [ ] Ambil definisi field content-type, loop, render komponen dari registry.
- [ ] Pakai `react-hook-form` untuk state & validasi sisi klien.
- [ ] Submit → `POST /admin/entries/:contentType`.
- [ ] Tampilkan error validasi dari server (format `{field, message}`) di field yang tepat.

### 4.5 Entry list
- [ ] Tabel entri per content-type dengan status (draft/published).
- [ ] Aksi: edit, hapus, publish.

### 4.6 Verifikasi (vertical slice penuh)
- [ ] Bikin content-type "product" via UI.
- [ ] Drag field "title" (string) → tersimpan.
- [ ] Isi entri product lewat form yang ter-generate → tersimpan.
- [ ] Entri muncul di Delivery API setelah dipublish.
- [ ] BARU setelah ini jalan tembus, tambahkan tipe field ke-2 (number).

---

## Peringatan

- Ini bagian yang membuat CMS lain (Directus, Payload) menghabiskan effort terbesar. Jangan meremehkan.
- Jangan bikin form berbeda untuk tiap content-type. Satu renderer dinamis untuk semua.
- Prioritaskan SATU tipe field bekerja end-to-end sebelum menambah yang lain. Horizontal (semua tipe setengah jadi) = jebakan.
- UX untuk non-teknis: label jelas, feedback error ramah, tidak ada jargon teknis di layar.

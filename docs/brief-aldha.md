# Brief Bagian Aldha: Portfolio, Evidence, Competency & Validation Management (SkillProf)

> File ini dipakai sebagai konteks untuk AI agent. Taruh di `docs/brief-aldha.md` pada repo SkillProf.
> Module Go: `github.com/saniaaww/skillprof`

---

## 1. Gambaran Project

SkillProf adalah aplikasi web dengan REST API (Go + Fiber, PostgreSQL, Clean Architecture) untuk membantu mahasiswa mengelola portofolio dan kompetensi, melampirkan bukti pendukung, dan mengajukan validasi.

Tiga jenis pengguna:

1. **Mahasiswa (student):** mengelola portofolio, kompetensi, bukti, dan pengajuan validasi.
2. **Validator:** memeriksa pengajuan dan bukti, lalu memberi keputusan validasi.
3. **Admin:** mengelola pengguna, role, kategori, dan data pendukung.

Alur utama: registrasi/login → buat portofolio → tambah kompetensi → lampirkan bukti → ajukan validasi → validator memeriksa dan memutuskan (`approved`, `rejected`, `revision_required`) → sistem menyimpan hasil dan riwayat → mahasiswa melihat status.

---

## 2. Status Pekerjaan Tim (ASUMSI, wajib diverifikasi agent dari repo)

| Anggota | Bagian | Status (asumsi) |
|---|---|---|
| Sania | Project setup & Authentication | Selesai (branch `feature/project-setup`, `feature/authentication`) |
| Cybil | Database & Category Management | Selesai (branch `feature/database`, `feature/category-management`): ERD, migration, seed, model, repository, CRUD kategori |
| **Aldha (bagian ini)** | Portfolio, Evidence, Competency, Validation | **Dikerjakan sekarang** |

**Agent wajib memverifikasi asumsi di atas dengan membaca repo** (struktur folder, migration, model, repository yang sudah ada) sebelum menulis kode. Jangan menebak nama tabel, kolom, atau fungsi. Jika ada yang ternyata belum ada, laporkan dulu.

File milik orang lain yang **tidak boleh diubah** tanpa izin:

- Authentication Sania: `app/model/user.go`, `app/repository/user_repository.go`, `app/repository/auth_session_repository.go`, `app/service/auth_service.go`, `app/delivery/http/auth_delivery.go`, `middleware/auth_middleware.go`, `routes/auth_routes.go`
- `main.go`, konfigurasi, koneksi database, logger
- Migration, seed, dan Category Management milik Cybil (kecuali menambah migration baru yang benar-benar dibutuhkan, dan itu harus dilaporkan dulu)

Jika perlu perubahan pada file di atas (misalnya mendaftarkan route di `main.go`), **tulis sebagai catatan** di `docs/database/catatan-integrasi.md`, jangan diedit langsung.

---

## 3. Tanggung Jawab Aldha

Branch:
- `feature/portfolio-management` (Portfolio, Evidence, Competency)
- `feature/validation-management` (dibuat dari branch di atas, karena validasi butuh portofolio dan kompetensi)

### A. Portfolio Management
- Membuat, menampilkan daftar, melihat detail, mengubah, dan menghapus portofolio.
- Menghubungkan portofolio dengan kategori (`categories`) dan pengguna.

### B. Evidence Management
- Menambah, menampilkan, mengubah, dan menghapus bukti pendukung (dokumen, sertifikat, foto, link proyek).
- Menghubungkan bukti dengan portofolio.

### C. Competency Management
- Menambah, menampilkan, mengubah, dan menghapus kompetensi mahasiswa.
- Menghubungkan kompetensi dengan kategori kompetensi (`competency_categories`).

### D. Validation Management
- Mengajukan validasi.
- Menampilkan daftar pengajuan dan melihat detail pengajuan.
- Memeriksa bukti.
- Memberikan keputusan validasi dan mengubah status pengajuan.
- Menyimpan catatan dan riwayat validasi.

---

## 4. Tabel yang Dipakai (struktur dari rancangan; VERIFIKASI dengan migration Cybil)

Sumber kebenaran adalah **file migration di repo**, bukan dokumen ini. Jika berbeda, ikuti migration dan catat perbedaannya.

### `portfolios`
`id` (PK), `user_id` (FK users), `category_id` (FK categories), `title` VARCHAR(150) NOT NULL, `description` TEXT, `start_date` DATE, `end_date` DATE, `created_at`, `updated_at`.

### `portfolio_evidences`
`id` (PK), `portfolio_id` (FK portfolios), `title` VARCHAR(150) NOT NULL, `description` TEXT, `file_url` TEXT, `evidence_type` VARCHAR(50), `created_at`, `updated_at`.

### `competencies`
`id` (PK), `user_id` (FK users), `category_id` (FK competency_categories), `name` VARCHAR(150) NOT NULL, `description` TEXT, `proficiency_level` VARCHAR(50), `created_at`, `updated_at`.

### `validations`
`id` (PK), `user_id` (FK users, pemilik pengajuan), `portfolio_id` (FK, nullable), `competency_id` (FK, nullable), `validator_id` (FK users, nullable), `status` VARCHAR(30) NOT NULL, `notes` TEXT, `submitted_at`, `reviewed_at`, `created_at`, `updated_at`.

Status: `pending`, `approved`, `rejected`, `revision_required`.

### `validation_history`
`id` (PK), `validation_id` (FK validations), `changed_by` (FK users), `previous_status` VARCHAR(30) nullable, `new_status` VARCHAR(30) NOT NULL, `notes` TEXT, `created_at`.

### Tabel pendukung dari bagian lain
- `users` (id, name, email, password, role_id), `roles` (admin, student, validator): milik Sania/Cybil.
- `categories` dan `competency_categories`: milik Cybil, hanya dibaca/direferensikan.

> Catatan dari review Authentication: `users.role_id` bisa NULL pada data lama karena register belum mengisinya. Saat memeriksa role di service, tangani kasus NULL dengan aman (anggap bukan validator/admin).

---

## 5. Aturan Bisnis

### Kepemilikan dan hak akses
- Role diambil dari token JWT/claim lewat `auth_middleware.go` yang sudah ada. **`user_id` selalu diambil dari token, tidak pernah dari body request.**
- **Student:** hanya boleh melihat, mengubah, dan menghapus data **miliknya sendiri** (portofolio, bukti, kompetensi, pengajuan). Melihat status dan riwayat pengajuannya sendiri.
- **Validator:** boleh melihat daftar dan detail pengajuan, memeriksa bukti terkait, dan memutuskan validasi.
- **Admin:** boleh semua, sesuai hak akses.
- Akses ke data milik orang lain mengembalikan 404 atau 403 (konsisten dengan pola yang sudah ada), bukan membocorkan keberadaan data.

### Portfolio
- `title` wajib; `category_id` harus ada di `categories`.
- Jika `start_date` dan `end_date` terisi, `end_date >= start_date`.
- Daftar mendukung pagination dan filter `category_id`.
- Menghapus portofolio yang sedang punya pengajuan `pending`: tolak dengan pesan jelas (atau ikuti perilaku ON DELETE di migration; laporkan mana yang dipakai).

### Evidence
- Bukti hanya bisa ditambah ke portofolio milik sendiri.
- `evidence_type` dibatasi (usulan): `certificate`, `document`, `photo`, `link`.
- Keputusan penyimpanan: **hanya menyimpan URL** di `file_url` (tanpa upload ke storage) kecuali diputuskan lain bersama tim. Validasi format URL.
- Bukti tidak boleh diubah/dihapus saat pengajuan terkait sedang `pending` (usulan; diskusikan).

### Competency
- `name` wajib; `category_id` harus ada di `competency_categories`.
- `proficiency_level` dibatasi (usulan): `beginner`, `intermediate`, `advanced`, `expert`.

### Validation
- Satu pengajuan untuk **tepat satu** portofolio **atau** satu kompetensi (tidak boleh keduanya, tidak boleh kosong keduanya). Objek harus milik user yang mengajukan.
- Status awal `pending`; `submitted_at` diisi saat diajukan.
- Tolak pengajuan baru jika objek yang sama masih punya pengajuan `pending`.
- Keputusan hanya oleh user ber-role **validator** (atau admin). Pengecekan role dilakukan di **service layer**.
- Validator tidak boleh memvalidasi pengajuan miliknya sendiri.
- Keputusan: `approved`, `rejected`, `revision_required`. `notes` wajib untuk `rejected` dan `revision_required`.
- Saat memutuskan: isi `validator_id` dan `reviewed_at`.
- **Setiap perubahan status menulis satu baris `validation_history`** (`previous_status`, `new_status`, `changed_by`, `notes`) dan **harus dalam satu transaksi** bersama update status. Pengajuan baru juga mencatat riwayat awal (`previous_status` NULL, `new_status` `pending`).
- Transisi status yang valid (usulan):
  - `pending` → `approved` | `rejected` | `revision_required`
  - `revision_required` → `pending` (setelah mahasiswa memperbaiki dan mengajukan ulang), lalu → `approved` | `rejected`
  - `approved` dan `rejected` bersifat final
  - Transisi lain ditolak dengan error jelas. Tulis aturan akhirnya di dokumentasi.

---

## 6. Usulan Endpoint (sesuaikan dengan pola routes yang sudah ada)

Semua endpoint di bawah `/api` (atau prefix yang sudah dipakai Sania) dan memakai auth middleware.

**Portfolio**
- `POST /portfolios`, `GET /portfolios`, `GET /portfolios/:id`, `PUT /portfolios/:id`, `DELETE /portfolios/:id`

**Evidence**
- `POST /portfolios/:id/evidences`, `GET /portfolios/:id/evidences`
- `GET /evidences/:id`, `PUT /evidences/:id`, `DELETE /evidences/:id`

**Competency**
- `POST /competencies`, `GET /competencies`, `GET /competencies/:id`, `PUT /competencies/:id`, `DELETE /competencies/:id`

**Validation**
- `POST /validations` (mengajukan)
- `GET /validations` (student: miliknya; validator/admin: semua, filter `status`)
- `GET /validations/:id` (detail, termasuk bukti terkait)
- `PATCH /validations/:id/decision` (khusus validator/admin)
- `GET /validations/:id/history`

Pola response (sukses, error, pagination) harus **sama persis** dengan yang dipakai di Authentication dan Category Management.

---

## 7. Implementasi Clean Architecture

- **Model:** struktur data (gunakan model dari Cybil jika sudah ada; tambahkan hanya yang kurang).
- **Repository:** akses database; query harus cocok dengan migration.
- **Service:** business logic dan pengecekan kepemilikan/role.
- **Delivery:** HTTP request/response, validasi input.
- **Routes:** pendaftaran endpoint (file route baru per fitur, mis. `routes/portfolio_routes.go`).

Aturan:
- Jangan membuat project Go baru.
- Ikuti gaya kode, penamaan, dan struktur folder yang sudah ada.
- Gunakan transaksi untuk operasi yang menyentuh lebih dari satu tabel.
- Gunakan query berparameter (tanpa string concatenation) untuk mencegah SQL injection.
- Jangan mengubah file milik orang lain; catat kebutuhan perubahan.

---

## 8. Koordinasi dan Git

- Kerjakan di branch sendiri: `feature/portfolio-management`, lalu `feature/validation-management`.
- Semua lewat Pull Request; **jangan merge ke `main` tanpa review**.
- Komit kecil per fitur dengan pesan jelas (mis. `feat(portfolio): tambah CRUD portofolio`).
- Pendaftaran route di `main.go` adalah milik Sania: tulis daftar route baru sebagai catatan untuknya.
- Jika ada kebutuhan perubahan struktur tabel, tulis sebagai usulan dan diskusikan dengan Cybil dan Sania; jangan ubah migration lama, buat migration baru bila memang perlu.

---

## 9. Pengujian

- Unit test service (kepemilikan, role, validasi input, transisi status).
- Test repository terhadap database test (migration dijalankan dari kosong).
- Test transaksi: update status dan insert history berhasil bersama, atau gagal bersama.
- Test handler: kode status dan format response.
- Uji alur lengkap: register → login → buat portofolio → tambah bukti → ajukan validasi → validator memutuskan → lihat riwayat.
- `gofmt`, `go vet ./...`, `go test ./...`.

---

## 10. Hasil Akhir yang Harus Diserahkan

1. Portfolio Management (model, repository, service, delivery, routes)
2. Evidence Management
3. Competency Management
4. Validation Management dan Validation History
5. Test untuk semua bagian
6. Dokumentasi endpoint (request, response, kode error) di `docs/api/` (mis. `docs/api/portfolio-validation.md`)
7. Aturan transisi status validasi
8. Catatan integrasi di `docs/database/catatan-integrasi.md`: route yang perlu didaftarkan di `main.go`, perubahan yang dibutuhkan pada Authentication atau database, dan asumsi yang terbukti berbeda dari repo
9. Hasil pengujian

---

## 11. Urutan Pengerjaan

1. Verifikasi repo: baca migration, model, repository, pola delivery/routes yang sudah ada. Laporkan, jangan ubah apa pun.
2. Portfolio Management
3. Evidence Management
4. Competency Management
5. Pengujian dan PR untuk `feature/portfolio-management`
6. Validation Management (pengajuan, daftar, detail, keputusan, riwayat)
7. Pengujian, uji alur lengkap, dokumentasi API
8. PR untuk `feature/validation-management`
9. Catatan integrasi untuk Sania

**Tujuan akhir:** satu aplikasi SkillProf yang terintegrasi, bukan tiga bagian yang jalan sendiri-sendiri.

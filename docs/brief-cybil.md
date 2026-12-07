# Brief Bagian Cybil: Database & Category Management (SkillProf)

> File ini dipakai sebagai konteks untuk AI agent. Taruh di `docs/brief-cybil.md` pada repo SkillProf.
> Module Go: `github.com/saniaaww/skillprof`

---

## 1. Gambaran Project

SkillProf adalah aplikasi web dengan REST API (Go + Fiber, PostgreSQL, Clean Architecture) untuk membantu mahasiswa mengelola portofolio dan kompetensi, melampirkan bukti pendukung, dan mengajukan validasi.

Tiga jenis pengguna:

1. **Mahasiswa (student):** mengelola portofolio, kompetensi, bukti, dan pengajuan validasi.
2. **Validator:** memeriksa pengajuan dan bukti, lalu memberi keputusan validasi.
3. **Admin:** mengelola pengguna, role, kategori, dan data pendukung.

Alur utama:

1. Mahasiswa registrasi dan login.
2. Mahasiswa membuat portofolio dan menambahkan kompetensi.
3. Mahasiswa melampirkan bukti (sertifikat, dokumen, foto, link proyek).
4. Mahasiswa mengajukan portofolio atau kompetensi untuk divalidasi.
5. Validator memeriksa lalu memutuskan: `approved`, `rejected`, atau `revision_required`.
6. Sistem menyimpan hasil dan riwayat validasi.
7. Mahasiswa melihat status dan hasilnya.

---

## 2. Pembagian Tugas Tim

| Anggota | Bagian | Branch |
|---|---|---|
| **Sania** (Git Master) | Project setup & Authentication | `feature/project-setup`, `feature/authentication` |
| **Cybil** (aku) | Database & Category Management | `feature/database`, `feature/category-management` |
| **Aldha** | Portfolio, Evidence, Competency, Validation Management | `feature/portfolio-management`, `feature/validation-management` |

**Sudah dikerjakan Sania (jangan diubah tanpa koordinasi):**

- `app/model/user.go`
- `app/repository/user_repository.go`
- `app/repository/auth_session_repository.go`
- `app/service/auth_service.go`
- `app/delivery/http/auth_delivery.go`
- `middleware/auth_middleware.go`
- `routes/auth_routes.go`
- Koneksi PostgreSQL, konfigurasi, logger, health check, `main.go`

---

## 3. Tanggung Jawab Cybil

### A. Database Design
- ERD keseluruhan sistem.
- Struktur tabel, primary key, foreign key, relasi.
- Tipe data, constraint, dan index.

### B. Migration & Seed
- Migration SQL seluruh tabel (urut sesuai dependensi FK, ada up dan down).
- Seed data awal (idempotent).
- Harus bisa dijalankan dari database kosong dan tidak bergantung pada tabel yang dibuat manual oleh Sania.

### C. Model & Repository
- Model sesuai struktur database.
- Repository untuk akses data; query harus cocok dengan migration.

### D. Category Management
- Tambah, tampilkan semua, lihat detail, ubah, dan hapus kategori (hapus harus memperhatikan relasi data).
- Berlaku untuk `categories` (portofolio) dan `competency_categories` (kompetensi).

---

## 4. Rancangan Awal Struktur Database (10 Tabel)

> Ini rancangan awal untuk direview bersama, **bukan final**. Perubahan harus didiskusikan dengan Sania dan Aldha dulu.

### 4.1 `roles`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(50) | NOT NULL, UNIQUE |
| description | TEXT | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Data: `admin`, `student`, `validator`.

### 4.2 `users`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(100) | NOT NULL |
| email | VARCHAR(150) | NOT NULL, UNIQUE |
| password | TEXT | NOT NULL |
| role_id | BIGINT | FK ke `roles.id` |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

**PENTING:** tabel ini sudah dipakai `user_repository.go` milik Sania. Nama tabel, nama kolom, dan tipe data harus kompatibel dengan query di file itu. Cek kode aslinya sebelum menentukan struktur final.

### 4.3 `auth_sessions`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| user_id | BIGINT | FK ke `users.id`, NOT NULL |
| refresh_token_hash | TEXT | NOT NULL, UNIQUE |
| expires_at | TIMESTAMPTZ | NOT NULL |
| revoked_at | TIMESTAMPTZ | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

- `auth_sessions.user_id` → `users.id`, **ON DELETE CASCADE**
- Index: `idx_auth_sessions_user_id`

**PENTING:** sudah dipakai `auth_session_repository.go` milik Sania. Struktur harus kompatibel.

### 4.4 `categories` (kategori portofolio)

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(100) | NOT NULL, UNIQUE |
| description | TEXT | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Contoh: Academic, Competition, Organization, Project, Certification, Volunteer.

### 4.5 `competency_categories`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| name | VARCHAR(100) | NOT NULL, UNIQUE |
| description | TEXT | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Contoh: Technical Skills, Soft Skills, Communication, Leadership, Programming, Database Management.

### 4.6 `portfolios`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| user_id | BIGINT | FK ke `users.id` |
| category_id | BIGINT | FK ke `categories.id` |
| title | VARCHAR(150) | NOT NULL |
| description | TEXT | Nullable |
| start_date | DATE | Nullable |
| end_date | DATE | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

### 4.7 `portfolio_evidences`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| portfolio_id | BIGINT | FK ke `portfolios.id` |
| title | VARCHAR(150) | NOT NULL |
| description | TEXT | Nullable |
| file_url | TEXT | Nullable |
| evidence_type | VARCHAR(50) | Jenis bukti |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Contoh bukti: sertifikat PDF, foto kegiatan, link GitHub, dokumen proyek.
**Perlu dibahas bersama:** file disimpan di local storage, cloud storage, atau hanya menyimpan URL.

### 4.8 `competencies`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| user_id | BIGINT | FK ke `users.id` |
| category_id | BIGINT | FK ke `competency_categories.id` |
| name | VARCHAR(150) | NOT NULL |
| description | TEXT | Nullable |
| proficiency_level | VARCHAR(50) | Tingkat kemampuan |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Contoh: Go Programming, PHP Programming, Database Design, UI/UX Design, Teamwork.

### 4.9 `validations`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| user_id | BIGINT | FK ke `users.id` (pemilik pengajuan) |
| portfolio_id | BIGINT | FK ke `portfolios.id`, nullable |
| competency_id | BIGINT | FK ke `competencies.id`, nullable |
| validator_id | BIGINT | FK ke `users.id`, nullable |
| status | VARCHAR(30) | NOT NULL |
| notes | TEXT | Nullable |
| submitted_at | TIMESTAMPTZ | Nullable |
| reviewed_at | TIMESTAMPTZ | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Status: `pending`, `approved`, `rejected`, `revision_required`.

Ketentuan:
- Satu pengajuan untuk **satu** portofolio **atau** satu kompetensi.
- `portfolio_id` dan `competency_id` tidak boleh sama-sama kosong atau sama-sama terisi.
- `validator_id` menunjuk ke user ber-role validator.
- Pengajuan baru berstatus `pending`.

### 4.10 `validation_history`

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | BIGSERIAL | PK |
| validation_id | BIGINT | FK ke `validations.id` |
| changed_by | BIGINT | FK ke `users.id` |
| previous_status | VARCHAR(30) | Nullable |
| new_status | VARCHAR(30) | NOT NULL |
| notes | TEXT | Nullable |
| created_at | TIMESTAMPTZ | DEFAULT CURRENT_TIMESTAMP |

Contoh perubahan: Pending → Approved, Pending → Rejected, Pending → Revision Required, Revision Required → Approved.

---

## 5. Relasi Antar Tabel (semua FK harus ada di ERD)

1. `roles` 1—N `users` (`users.role_id`)
2. `users` 1—N `auth_sessions` (`auth_sessions.user_id`)
3. `users` 1—N `portfolios` (`portfolios.user_id`)
4. `categories` 1—N `portfolios` (`portfolios.category_id`)
5. `portfolios` 1—N `portfolio_evidences` (`portfolio_evidences.portfolio_id`)
6. `users` 1—N `competencies` (`competencies.user_id`)
7. `competency_categories` 1—N `competencies` (`competencies.category_id`)
8. `users` 1—N `validations` sebagai pemilik (`validations.user_id`)
9. `portfolios` / `competencies` menjadi objek validasi (`validations.portfolio_id`, `validations.competency_id`)
10. `users` 1—N `validations` sebagai validator (`validations.validator_id`)
11. `validations` 1—N `validation_history` (`validation_history.validation_id`)
12. `users` 1—N `validation_history` (`validation_history.changed_by`)

Total ada **13 foreign key** (relasi no. 9 mencakup dua FK: `portfolio_id` dan `competency_id`). Yang menunjuk ke `users` ada 6 FK: `auth_sessions.user_id`, `portfolios.user_id`, `competencies.user_id`, `validations.user_id`, `validations.validator_id`, dan `validation_history.changed_by`. Pastikan keenamnya muncul di ERD.

---

## 6. Usulan Detail Desain (HARUS DIDISKUSIKAN, jangan diterapkan sepihak)

Hal-hal berikut belum ditentukan di rancangan awal. Agent boleh mengusulkan, tapi tandai sebagai **usulan** di dokumen.

- **ON DELETE tiap FK**, usulan awal:
  - `portfolios.user_id`, `competencies.user_id`, `validations.user_id`: CASCADE
  - `portfolios.category_id`, `competencies.category_id`: **RESTRICT** (kategori yang masih dipakai tidak boleh terhapus)
  - `portfolio_evidences.portfolio_id`, `validation_history.validation_id`: CASCADE
  - `validations.portfolio_id`, `validations.competency_id`: CASCADE
  - `validations.validator_id`: SET NULL
  - `validation_history.changed_by`: RESTRICT
- **CHECK constraint:**
  - `validations.status IN ('pending','approved','rejected','revision_required')`
  - `validations`: tepat satu dari `portfolio_id` / `competency_id` terisi (misalnya `num_nonnulls(portfolio_id, competency_id) = 1`)
  - `portfolios`: `end_date >= start_date` bila keduanya terisi
- **Index** pada kolom FK yang sering di-query, ditambah `validations(status)` dan `validations(validator_id)`.
- **Validator harus ber-role validator** tidak bisa dijamin lewat CHECK biasa, jadi ditegakkan di service layer (catatan untuk Aldha).
- **`updated_at`** otomatis (trigger) atau diatur di repository; putuskan bersama.
- **`users.role_id`** apakah NOT NULL dan default role `student`; sesuaikan dengan logika register milik Sania.

---

## 7. Koordinasi

### Dengan Sania
1. Review PR `feature/project-setup` dan `feature/authentication`.
2. Pastikan struktur database cocok dengan query repository Authentication.
3. Pastikan `users` dan `auth_sessions` tidak dibuat dengan nama/kolom berbeda.
4. Perubahan struktur didiskusikan dulu; feedback lewat komentar PR.
5. Sania juga akan mereview pekerjaan Cybil.

### Dengan Aldha
1. Kirim ERD dan struktur tabel.
2. Diskusikan field yang dibutuhkan tiap fitur.
3. Pastikan nama tabel/kolom cocok dengan repository Aldha.
4. Koordinasikan relasi portfolio, evidence, competency, validation.
5. Terima feedback bila ada struktur yang tidak sesuai.

**Jangan sampai struktur database Cybil berbeda dari kebutuhan repository Aldha.**

---

## 8. Migration & Seed

Migration harus mencakup: pembuatan tabel, PK, FK, UNIQUE, NOT NULL, DEFAULT, dan index, dengan urutan mengikuti dependensi FK.

Urutan yang disarankan:

1. `roles`
2. `users`
3. `auth_sessions`
4. `categories`
5. `competency_categories`
6. `portfolios`
7. `portfolio_evidences`
8. `competencies`
9. `validations`
10. `validation_history`

Seed awal:
- Role: admin, student, validator
- Kategori portofolio
- Kategori kompetensi

Syarat:
1. Berjalan di database baru yang kosong.
2. Ada up dan down (rollback) sesuai tool yang dipakai.
3. Seed tidak menghasilkan duplikat bila dijalankan ulang (mis. `ON CONFLICT DO NOTHING`).
4. Tidak mengandalkan tabel yang dibuat manual oleh Sania.
5. Bisa dipakai seluruh anggota tim dengan konfigurasi database yang sama.

Gunakan tool migration yang sudah ada di repo. Jika belum ada, tanyakan dulu sebelum memilih (mis. golang-migrate).

---

## 9. Implementasi Clean Architecture

Ikuti struktur project yang sudah ada:

- **Model:** struktur data
- **Repository:** akses database
- **Service:** business logic
- **Delivery:** HTTP request dan response
- **Routes:** pendaftaran endpoint

Aturan:
- Jangan membuat project Go baru.
- Jangan mengubah `main.go`, konfigurasi, atau file Authentication milik Sania tanpa koordinasi. Jika perlu perubahan, tulis sebagai catatan.
- Ikuti gaya kode dan pola penamaan yang sudah ada (contoh acuan: file `auth_*` dan `user_repository.go`).

---

## 10. Git & Pull Request

- Kerjakan di branch sendiri: `feature/database` dan `feature/category-management`.
- Semua lewat Pull Request; **jangan merge ke `main` tanpa review dan koordinasi**.
- Review PR Sania (`feature/project-setup`, `feature/authentication`) dan PR Aldha ketika tersedia.
- Pastikan tidak ada konflik dengan branch utama.

---

## 11. Pengujian

- Migration dari database kosong
- Seed (termasuk dijalankan dua kali)
- Primary key dan foreign key
- Constraint (UNIQUE, NOT NULL, CHECK)
- Repository
- CRUD Category
- Integrasi dengan Authentication
- `gofmt`, `go vet ./...`, `go test ./...`

---

## 12. Hasil Akhir yang Harus Diserahkan

1. ERD final SkillProf
2. Data dictionary seluruh tabel
3. Penjelasan relasi antar tabel
4. File migration SQL
5. File seed
6. Model dan repository
7. Implementasi Category Management
8. Dokumentasi cara menjalankan migration
9. Hasil pengujian
10. Catatan perubahan yang diperlukan pada Authentication Sania
11. Catatan struktur database yang harus dipakai Aldha
12. Status review PR Sania dan feedback yang diberikan

Lokasi dokumen yang disarankan: `docs/database/` (`erd.md`, `data-dictionary.md`, `relasi.md`, `migration.md`, `catatan-integrasi.md`).

---

## 13. Urutan Pengerjaan

1. Review PR Project Setup dan Authentication milik Sania
2. Buat ERD dan rancangan struktur tabel
3. Kirim ERD ke Sania dan Aldha untuk direview
4. Diskusikan perubahan jika perlu
5. Finalisasi struktur bersama
6. Migration dan seed
7. Model dan repository
8. Category Management
9. Pengujian
10. Buat Pull Request
11. Integrasi dengan Authentication dan Portfolio & Validation
12. Pastikan semua berjalan di `main`

**Tujuan akhir:** satu aplikasi SkillProf yang terintegrasi, bukan tiga bagian yang jalan sendiri-sendiri.

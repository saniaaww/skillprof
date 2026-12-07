# Catatan Integrasi

## Untuk Sania (Authentication)

1. **`users.role_id` nullable** — `Register` di `auth_service.go` tidak
   mengisi `RoleID`, sehingga INSERT mengirim NULL. Karena itu kolom dibuat
   NULLABLE (bukan NOT NULL default student seperti usulan awal brief).
   **USULAN:** isi `role_id` dengan role `student` saat register
   (query `SELECT id FROM roles WHERE name = 'student'`), lalu kolom bisa
   dibuat NOT NULL.
2. **Tabel `users` & `auth_sessions` kompatibel** — nama kolom & tipe mengikuti
   query di `user_repository.go` dan `auth_session_repository.go`. Tidak ada
   perubahan yang perlu dilakukan di repository milikmu.
3. **`updated_at` via trigger** — tabel dengan `updated_at` memakai trigger
   `set_updated_at()`. Query UPDATE kamu tidak perlu mengisi `updated_at`.
   **USULAN:** alternatifnya update lewat repository; putuskan bersama.
4. **Role middleware belum ada** — JWT hanya membawa `user_id`. Endpoint
   kategori saat ini dilindungi `AuthMiddleware` saja. Untuk membatasi
   kategori ke role admin, perlu role-based middleware (cek role dari DB atau
   menambah claim role di JWT). **USULAN** untuk dikerjakan bersama.

## Untuk Aldha (Portfolio, Evidence, Competency, Validation)

1. **Struktur tabel final (untuk dipakai repository-mu):**

   - `portfolios(user_id, category_id, title, description, start_date, end_date, created_at, updated_at)`
   - `portfolio_evidences(portfolio_id, title, description, file_url, evidence_type, created_at, updated_at)`
   - `competencies(user_id, category_id, name, description, proficiency_level, created_at, updated_at)`
   - `validations(user_id, portfolio_id, competency_id, validator_id, status, notes, submitted_at, reviewed_at, created_at, updated_at)`
   - `validation_history(validation_id, changed_by, previous_status, new_status, notes, created_at)`

2. **`validations`: tepat satu target** — CHECK `num_nonnulls(portfolio_id, competency_id) = 1`
   sudah ditegakkan di database. Satu pengajuan = satu portofolio ATAU satu kompetensi.
3. **Status validasi** — `pending`, `approved`, `rejected`, `revision_required`
   (CHECK di DB). Pengajuan baru berstatus `pending`.
4. **Validator harus ber-role validator** — tidak bisa dipaksa lewat CHECK,
   jadi ditegakkan di service layer (bagianmu): cek `users.role_id` mengarah
   ke role `validator` sebelum mengisi `validator_id`.
5. **`evidence_type` bebas** — VARCHAR(50) tanpa CHECK; isi contoh: `certificate`,
   `photo`, `link`, `document`. **USULAN:** jika ingin enum, diskusikan nilai pastinya.
6. **ON DELETE yang mempengaruhimu:**
   - hapus kategori yang masih dipakai → ditolak (RESTRICT, error FK `23503`)
   - hapus portofolio → evidence & validation terkait ikut terhapus (CASCADE)
   - hapus user → portofolio, kompetensi, pengajuan ikut terhapus (CASCADE)
7. **`updated_at` otomatis via trigger** — UPDATE tanpa menyentuh `updated_at`.
8. **Model Go sudah tersedia** di `app/model/` (portfolio.go, competency.go,
   validation.go) — sesuaikan JSON tag bila perlu, koordinasikan dulu.

## Perlu perubahan di main.go (BELUM dilakukan — milik Sania)

Untuk mengaktifkan Category Management, `main.go` perlu wiring berikut
(sebagai catatan; aku tidak mengubah file ini tanpa izin):

```go
categoryRepo := repository.NewCategoryRepository(dbPool)
competencyCategoryRepo := repository.NewCompetencyCategoryRepository(dbPool)

categoryService := service.NewCategoryService(categoryRepo)
competencyCategoryService := service.NewCompetencyCategoryService(competencyCategoryRepo)

categoryDelivery := httpdelivery.NewCategoryDelivery(categoryService)
competencyCategoryDelivery := httpdelivery.NewCompetencyCategoryDelivery(competencyCategoryService)

routes.RegisterCategoryRoutes(app, categoryDelivery, competencyCategoryDelivery, cfg)
```

## Daftar USULAN (perlu diskusi tim)

| # | USULAN | Lokasi | Alasan |
|---|---|---|---|
| 1 | `users.role_id` NULLABLE | 000002_create_users | kompatibel dengan Register yang mengirim NULL |
| 2 | Trigger `set_updated_at()` | 000001_create_roles | konsisten tanpa bergantung kode repository |
| 3 | ON DELETE RESTRICT untuk kategori | 000004/000005/000006/000008 | kategori terpakai tidak boleh terhapus |
| 4 | ON DELETE CASCADE portofolio/kompetensi/pengajuan | 000006/000007/000008/000009 | data anak milik entitas induk |
| 5 | `validator_id` SET NULL | 000009 | riwayat pengajuan tetap ada |
| 6 | `changed_by` RESTRICT | 000010 | audit trail terjaga |
| 7 | CHECK status validations & history | 000009/000010 | integritas enum di level DB |
| 8 | CHECK `num_nonnulls(...) = 1` | 000009 | satu pengajuan satu objek |
| 9 | CHECK `end_date >= start_date` | 000006 | integritas rentang tanggal |
| 10 | Endpoint kategori di belakang AuthMiddleware (belum role admin) | routes/category_routes.go | role middleware belum ada |

Semua usulan di atas tidak menyentuh query Authentication Sania yang sudah ada.

## Catatan Aldha — Portfolio, Evidence, Competency (branch feature/portfolio-management)

### Route yang perlu didaftarkan di main.go (milik Sania, BELUM diedit)

```go
portfolioRepo := repository.NewPortfolioRepository(dbPool)
evidenceRepo := repository.NewEvidenceRepository(dbPool)
competencyRepo := repository.NewCompetencyRepository(dbPool)
roleRepo := repository.NewRoleRepository(dbPool)

portfolioService := service.NewPortfolioService(portfolioRepo, categoryRepo, roleRepo)
evidenceService := service.NewEvidenceService(evidenceRepo, portfolioRepo, roleRepo)
competencyService := service.NewCompetencyService(competencyRepo, competencyCategoryRepo, roleRepo)

portfolioDelivery := httpdelivery.NewPortfolioDelivery(portfolioService)
evidenceDelivery := httpdelivery.NewEvidenceDelivery(evidenceService)
competencyDelivery := httpdelivery.NewCompetencyDelivery(competencyService)

routes.RegisterPortfolioRoutes(app, portfolioDelivery, cfg)
routes.RegisterEvidenceRoutes(app, evidenceDelivery, cfg)
routes.RegisterCompetencyRoutes(app, competencyDelivery, cfg)
```

Endpoint baru (semua di belakang AuthMiddleware, `user_id` dari JWT):
- `POST/GET /portfolios`, `GET/PUT/DELETE /portfolios/:id` (pagination `?page=&limit=&category_id=`)
- `POST/GET /portfolios/:id/evidences`, `GET/PUT/DELETE /evidences/:id`
- `POST/GET /competencies`, `GET/PUT/DELETE /competencies/:id`

### Perilaku yang menyimpang dari migration (ditegakkan di service, bukan mengubah migration)

1. Hapus/ubah portofolio, bukti, atau kompetensi dengan pengajuan `pending` ditolak 409 di service, padahal FK migration memakai CASCADE. Alasannya: mencegah pengajuan yang sedang berjalan hilang diam-diam.
2. `evidence_type` dibatasi `certificate|document|photo|link` dan `proficiency_level` dibatasi `beginner|intermediate|advanced|expert` — hanya divalidasi di service, kolom DB tetap VARCHAR bebas.

### Ketergantungan pada Authentication (belum ada, bukan blocker)

- JWT hanya membawa `user_id`; pengecekan role dilakukan via `RoleRepository.FindRoleNameByUserID` (join `users`-`roles`). `users.role_id` NULL dianggap bukan admin/validator.
- `main.go` belum memanggil route-route di atas; semua handler sudah diuji via unit/integration test tanpa main.go.

### Hasil pengujian (fitur portfolio-management)

- `gofmt`, `go vet ./...`, `go build ./...` bersih.
- `go test ./...` PASS termasuk: 11 unit test service portfolio, 10 evidence, 8 competency, handler test tiap delivery, dan 3 integration test repository terhadap Postgres 17 (migration dari database kosong + seed).

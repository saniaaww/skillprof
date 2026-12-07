# Catatan Integrasi Aldha — Validation Management

## File yang ditambahkan
- `app/model/validation_request.go`
- `app/repository/validation_repository.go`
- `app/service/validation_service.go`
- `app/service/validation_service_test.go`
- `app/delivery/http/validation_delivery.go`
- `routes/validation_routes.go`
- `docs/api/validation-management.md`

## Registrasi yang perlu dilakukan Sania di `main.go`
File `main.go` sengaja tidak diubah. Setelah membuat `roleRepo`, `portfolioRepo`, `competencyRepo`, `evidenceRepo`, dan `validationRepo`, inisialisasikan service/delivery lalu daftarkan route:

```go
roleRepo := repository.NewRoleRepository(dbPool)
portfolioRepo := repository.NewPortfolioRepository(dbPool)
competencyRepo := repository.NewCompetencyRepository(dbPool)
evidenceRepo := repository.NewEvidenceRepository(dbPool)
validationRepo := repository.NewValidationRepository(dbPool)

validationService := service.NewValidationService(
    validationRepo,
    portfolioRepo,
    competencyRepo,
    evidenceRepo,
    roleRepo,
)
validationDelivery := httpdelivery.NewValidationDelivery(validationService)

api := app.Group("/api")
routes.RegisterValidationRoutes(api, validationDelivery, cfg)
```

Sesuaikan dengan inisialisasi fitur lain yang sudah ada agar tidak membuat repository ganda. Jika Sania memilih satu `api` group bersama, daftarkan route di group tersebut.

## Asumsi dan keputusan
- Migration `000009` dan `000010` sudah ada di branch dasar; tidak ada migration baru yang dibutuhkan.
- Bukti portofolio dibaca melalui `EvidenceRepository` yang sudah ada.
- Role dibaca melalui `RoleRepository.FindRoleNameByUserID`; role `NULL` tidak mendapat hak validator/admin.
- File authentication, migration, seed, konfigurasi, koneksi database, dan `main.go` tidak diubah.
- Keputusan validasi dan insert history dijalankan dalam satu transaksi.
- Re-submit setelah `revision_required` menggunakan ID pengajuan yang sama melalui `POST /api/validations/:id/resubmit`; perubahan status dan riwayat ditulis atomik.

## Temuan wiring route pada `main.go` branch dasar
Saat diperiksa, `main.go` baru memanggil `RegisterAuthRoutes`. File route Portfolio, Evidence, dan Competency memang sudah tersedia, tetapi belum didaftarkan dari `main.go`. Ini perlu dikoordinasikan ke Sania karena `main.go` termasuk file integrasi miliknya. Daftar yang perlu dipertimbangkan:
- `routes.RegisterPortfolioRoutes(...)`
- `routes.RegisterEvidenceRoutes(...)`
- `routes.RegisterCompetencyRoutes(...)`
- `routes.RegisterValidationRoutes(...)`

Jangan menyalin contoh inisialisasi secara mentah bila repository/service/delivery terkait sudah dibuat di bagian inisialisasi lain; pastikan hanya satu instance per dependency.

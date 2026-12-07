# Cara Menjalankan Migration & Seed

## Prasyarat

- PostgreSQL berjalan
- CLI golang-migrate terpasang (`migrate -version`)

  ```bash
  # Windows (Scoop / manual) atau Linux/macOS:
  # https://github.com/golang-migrate/migrate/releases
  ```

- Environment variable DSN:

  ```bash
  # PowerShell
  $env:DATABASE_URL = "postgres://postgres:password@localhost:5432/skillprof?sslmode=disable"
  ```

## 1. Buat database (jika belum ada)

```bash
psql -U postgres -c "CREATE DATABASE skillprof;"
```

## 2. Jalankan migration (up)

```bash
migrate -path migrations -database "$env:DATABASE_URL" up
```

Migration berurutan sesuai dependensi FK:

1. 000001 roles
2. 000002 users
3. 000003 auth_sessions
4. 000004 categories
5. 000005 competency_categories
6. 000006 portfolios
7. 000007 portfolio_evidences
8. 000008 competencies
9. 000009 validations
10. 000010 validation_history

Tidak ada ketergantungan pada tabel yang dibuat manual — semuanya dibuat
oleh migration, termasuk `users` dan `auth_sessions` yang dipakai oleh
Authentication Sania.

## 3. Seed data awal

```bash
psql "$env:DATABASE_URL" -f seeds/000001_seed_initial_data.sql
```

Seed bersifat idempotent (`ON CONFLICT DO NOTHING`) sehingga aman dijalankan
berulang. Isi seed: 3 role (admin, student, validator), 6 kategori portofolio,
6 kategori kompetensi.

## 4. Rollback (down)

```bash
# rollback satu migration
migrate -path migrations -database "$env:DATABASE_URL" down 1

# rollback semua
migrate -path migrations -database "$env:DATABASE_URL" down
```

## Catatan

- Database kosong: migration + seed sudah cukup, tidak perlu statement manual.
- `users` dan `auth_sessions` dibuat kompatibel dengan query di
  `app/repository/user_repository.go` dan `auth_session_repository.go`.
- Perubahan skema ditandai USULAN di file migration dan di
  `catatan-integrasi.md`; finalisasi menunggu diskusi tim.

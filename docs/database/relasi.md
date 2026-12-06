# Relasi Antar Tabel

13 foreign key, sesuai ERD. Berikut penjelasan bisnis setiap relasi.

1. **roles 1—N users** (`users.role_id`) — satu role dimiliki banyak user.
   ON DELETE RESTRICT: role tidak bisa dihapus selama masih dipakai.
2. **users 1—N auth_sessions** (`auth_sessions.user_id`) — satu user bisa
   punya banyak sesi refresh token. ON DELETE CASCADE (ditetapkan brief):
   user terhapus → semua sesi ikut terhapus.
3. **users 1—N portfolios** (`portfolios.user_id`) — portofolio milik satu
   user. ON DELETE CASCADE (**USULAN**): portofolio ikut terhapus bersama
   pemilik.
4. **categories 1—N portfolios** (`portfolios.category_id`) — satu kategori
   menaungi banyak portofolio. ON DELETE RESTRICT (**USULAN**): kategori yang
   masih dipakai portofolio tidak boleh dihapus. Ditegakkan juga di service
   layer dengan respons `409 Conflict` (`ErrCategoryStillInUse`).
5. **portfolios 1—N portfolio_evidences** (`portfolio_evidences.portfolio_id`)
   — bukti milik satu portofolio. ON DELETE CASCADE (**USULAN**).
6. **users 1—N competencies** (`competencies.user_id`) — kompetensi milik satu
   user. ON DELETE CASCADE (**USULAN**).
7. **competency_categories 1—N competencies** (`competencies.category_id`) —
   ON DELETE RESTRICT (**USULAN**): kategori kompetensi yang masih dipakai
   tidak boleh dihapus (`ErrCompetencyCategoryStillInUse`).
8. **users 1—N validations** (`validations.user_id`) — user sebagai pemilik
   pengajuan. ON DELETE CASCADE (**USULAN**).
9. **portfolios/competencies 1—N validations** (`validations.portfolio_id`,
   `validations.competency_id`) — objek yang divalidasi. Satu pengajuan hanya
   untuk satu objek (CHECK `num_nonnulls = 1`). ON DELETE CASCADE (**USULAN**):
   objek terhapus → pengajuannya ikut terhapus.
10. **users 1—N validations** (`validations.validator_id`) — user ber-role
    validator yang memeriksa. ON DELETE SET NULL (**USULAN**): validator
    terhapus → pengajuan tetap ada tanpa validator.
11. **validations 1—N validation_history** (`validation_history.validation_id`)
    — riwayat perubahan status. ON DELETE CASCADE (**USULAN**).
12. **users 1—N validation_history** (`validation_history.changed_by`) — user
    yang melakukan perubahan. ON DELETE RESTRICT (**USULAN**): user yang punya
    riwayat perubahan tidak boleh dihapus.

## Rangkuman tindakan ON DELETE

| Tindakan | FK |
|---|---|
| CASCADE | auth_sessions.user_id, portfolios.user_id, portfolio_evidences.portfolio_id, competencies.user_id, validations.user_id, validations.portfolio_id, validations.competency_id, validation_history.validation_id |
| RESTRICT | users.role_id, portfolios.category_id, competencies.category_id, validation_history.changed_by |
| SET NULL | validations.validator_id |

## Integritas aplikasi (tidak bisa dipaksa DB)

- `validations.validator_id` harus menunjuk user ber-role `validator` —
  dicek di service layer (tugas Aldha).
- `users.role_id` boleh NULL untuk sementara karena `auth_service.Register`
  belum mengisi role (catatan untuk Sania).

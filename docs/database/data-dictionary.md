# Data Dictionary SkillProf

Semua kolom timestamp memakai `TIMESTAMPTZ` (UTC) dengan
`DEFAULT CURRENT_TIMESTAMP`; `updated_at` diperbarui otomatis oleh trigger
`set_updated_at()` (**USULAN**, lihat catatan).

## roles

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| name | VARCHAR(50) | NOT NULL, UNIQUE | admin / student / validator |
| description | TEXT | NULL | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## users

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| name | VARCHAR(100) | NOT NULL | |
| email | VARCHAR(150) | NOT NULL, UNIQUE | |
| password | TEXT | NOT NULL | hash bcrypt |
| role_id | BIGINT | NULL, FK roles.id ON DELETE RESTRICT | **USULAN**: NULLABLE karena Register milik Sania belum mengisi role |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## auth_sessions

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | NOT NULL, FK users.id ON DELETE CASCADE | |
| refresh_token_hash | TEXT | NOT NULL, UNIQUE | hash SHA-256 |
| expires_at | TIMESTAMPTZ | NOT NULL | |
| revoked_at | TIMESTAMPTZ | NULL | diisi saat logout/rotate |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## categories (kategori portofolio)

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| name | VARCHAR(100) | NOT NULL, UNIQUE | |
| description | TEXT | NULL | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## competency_categories (kategori kompetensi)

Struktur identik dengan `categories`.

## portfolios

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | NOT NULL, FK users.id ON DELETE CASCADE | |
| category_id | BIGINT | NOT NULL, FK categories.id ON DELETE RESTRICT | |
| title | VARCHAR(150) | NOT NULL | |
| description | TEXT | NULL | |
| start_date | DATE | NULL | |
| end_date | DATE | NULL | CHECK end_date >= start_date |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## portfolio_evidences

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| portfolio_id | BIGINT | NOT NULL, FK portfolios.id ON DELETE CASCADE | |
| title | VARCHAR(150) | NOT NULL | |
| description | TEXT | NULL | |
| file_url | TEXT | NULL | URL/file path bukti |
| evidence_type | VARCHAR(50) | NULL | mis. certificate, photo, link |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## competencies

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | NOT NULL, FK users.id ON DELETE CASCADE | |
| category_id | BIGINT | NOT NULL, FK competency_categories.id ON DELETE RESTRICT | |
| name | VARCHAR(150) | NOT NULL | |
| description | TEXT | NULL | |
| proficiency_level | VARCHAR(50) | NULL | mis. beginner/intermediate/advanced |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

## validations

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | NOT NULL, FK users.id ON DELETE CASCADE | pemilik pengajuan |
| portfolio_id | BIGINT | NULL, FK portfolios.id ON DELETE CASCADE | |
| competency_id | BIGINT | NULL, FK competencies.id ON DELETE CASCADE | |
| validator_id | BIGINT | NULL, FK users.id ON DELETE SET NULL | |
| status | VARCHAR(30) | NOT NULL | pending / approved / rejected / revision_required |
| notes | TEXT | NULL | |
| submitted_at | TIMESTAMPTZ | NULL | |
| reviewed_at | TIMESTAMPTZ | NULL | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

CHECK: `num_nonnulls(portfolio_id, competency_id) = 1` — tepat satu target validasi.
Keputusan `validator ber-role validator` ditegakkan di service layer (catatan untuk Aldha).

## validation_history

| Kolom | Tipe | Constraint | Keterangan |
|---|---|---|---|
| id | BIGSERIAL | PK | |
| validation_id | BIGINT | NOT NULL, FK validations.id ON DELETE CASCADE | |
| changed_by | BIGINT | NOT NULL, FK users.id ON DELETE RESTRICT | |
| previous_status | VARCHAR(30) | NULL | status sebelum perubahan |
| new_status | VARCHAR(30) | NOT NULL | |
| notes | TEXT | NULL | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | |

# ERD SkillProf

## Diagram

```mermaid
erDiagram
    ROLES ||--o{ USERS : assigns
    USERS ||--o{ AUTH_SESSIONS : has
    USERS ||--o{ PORTFOLIOS : owns
    CATEGORIES ||--o{ PORTFOLIOS : categorizes
    PORTFOLIOS ||--o{ PORTFOLIO_EVIDENCES : contains
    USERS ||--o{ COMPETENCIES : owns
    COMPETENCY_CATEGORIES ||--o{ COMPETENCIES : categorizes
    USERS ||--o{ VALIDATIONS : submits
    PORTFOLIOS ||--o{ VALIDATIONS : validated_as
    COMPETENCIES ||--o{ VALIDATIONS : validated_as
    USERS ||--o{ VALIDATIONS : reviews
    VALIDATIONS ||--o{ VALIDATION_HISTORY : tracks
    USERS ||--o{ VALIDATION_HISTORY : changes

    ROLES {
        bigint id PK
        varchar name UK
        text description
        timestamptz created_at
        timestamptz updated_at
    }

    USERS {
        bigint id PK
        varchar name
        varchar email UK
        text password
        bigint role_id FK
        timestamptz created_at
        timestamptz updated_at
    }

    AUTH_SESSIONS {
        bigint id PK
        bigint user_id FK
        text refresh_token_hash UK
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }

    CATEGORIES {
        bigint id PK
        varchar name UK
        text description
        timestamptz created_at
        timestamptz updated_at
    }

    COMPETENCY_CATEGORIES {
        bigint id PK
        varchar name UK
        text description
        timestamptz created_at
        timestamptz updated_at
    }

    PORTFOLIOS {
        bigint id PK
        bigint user_id FK
        bigint category_id FK
        varchar title
        text description
        date start_date
        date end_date
        timestamptz created_at
        timestamptz updated_at
    }

    PORTFOLIO_EVIDENCES {
        bigint id PK
        bigint portfolio_id FK
        varchar title
        text description
        text file_url
        varchar evidence_type
        timestamptz created_at
        timestamptz updated_at
    }

    COMPETENCIES {
        bigint id PK
        bigint user_id FK
        bigint category_id FK
        varchar name
        text description
        varchar proficiency_level
        timestamptz created_at
        timestamptz updated_at
    }

    VALIDATIONS {
        bigint id PK
        bigint user_id FK
        bigint portfolio_id FK
        bigint competency_id FK
        bigint validator_id FK
        varchar status
        text notes
        timestamptz submitted_at
        timestamptz reviewed_at
        timestamptz created_at
        timestamptz updated_at
    }

    VALIDATION_HISTORY {
        bigint id PK
        bigint validation_id FK
        bigint changed_by FK
        varchar previous_status
        varchar new_status
        text notes
        timestamptz created_at
    }
```

## Ringkasan FK (13 relasi)

| # | Tabel anak | Kolom | Tabel induk | ON DELETE |
|---|---|---|---|---|
| 1 | users | role_id | roles.id | RESTRICT |
| 2 | auth_sessions | user_id | users.id | CASCADE |
| 3 | portfolios | user_id | users.id | CASCADE |
| 4 | portfolios | category_id | categories.id | RESTRICT |
| 5 | portfolio_evidences | portfolio_id | portfolios.id | CASCADE |
| 6 | competencies | user_id | users.id | CASCADE |
| 7 | competencies | category_id | competency_categories.id | RESTRICT |
| 8 | validations | user_id | users.id | CASCADE |
| 9 | validations | portfolio_id | portfolios.id | CASCADE |
| 10 | validations | competency_id | competencies.id | CASCADE |
| 11 | validations | validator_id | users.id | SET NULL |
| 12 | validation_history | validation_id | validations.id | CASCADE |
| 13 | validation_history | changed_by | users.id | RESTRICT |

FK menuju `users`: 6 (`auth_sessions.user_id`, `portfolios.user_id`,
`competencies.user_id`, `validations.user_id`, `validations.validator_id`,
`validation_history.changed_by`).

Semua pilihan ON DELETE adalah **USULAN** (lihat `catatan-integrasi.md`);
yang dipastikan final hanya `auth_sessions.user_id -> CASCADE` sesuai brief.

> Catatan: struktur validasi tidak memakai tabel `submissions` terpisah
> seperti ERD awal di README. `validations` langsung menunjuk ke
> `portfolios` atau `competencies` (satu pengajuan = satu objek). ERD README
> adalah rancangan awal yang digantikan oleh brief.

-- Kompatibel dengan app/repository/user_repository.go:
-- INSERT (name, email, password, role_id)
-- SELECT  id, name, email, password, role_id, created_at, updated_at
--
-- USULAN: role_id dibuat NULLABLE karena service Register milik Sania belum
-- mengisi role_id (akan ter-insert NULL). Lihat docs/database/catatan-integrasi.md.
CREATE TABLE users (
    id         BIGSERIAL    PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    email      VARCHAR(150) NOT NULL,
    password   TEXT         NOT NULL,
    role_id    BIGINT,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT fk_users_role FOREIGN KEY (role_id)
        REFERENCES roles (id) ON DELETE RESTRICT
);

CREATE INDEX idx_users_role_id ON users (role_id);

CREATE TRIGGER trg_users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

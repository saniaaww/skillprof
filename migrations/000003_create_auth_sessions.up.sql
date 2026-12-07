-- Kompatibel dengan app/repository/auth_session_repository.go:
-- INSERT (user_id, refresh_token_hash, expires_at)
-- SELECT user_id, expires_at ... WHERE refresh_token_hash = $1
-- UPDATE ... SET revoked_at = CURRENT_TIMESTAMP WHERE refresh_token_hash = $1
CREATE TABLE auth_sessions (
    id                 BIGSERIAL   PRIMARY KEY,
    user_id            BIGINT      NOT NULL,
    refresh_token_hash TEXT        NOT NULL,
    expires_at         TIMESTAMPTZ NOT NULL,
    revoked_at         TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_auth_sessions_refresh_token_hash UNIQUE (refresh_token_hash),
    CONSTRAINT fk_auth_sessions_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX idx_auth_sessions_user_id ON auth_sessions (user_id);

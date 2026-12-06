-- USULAN ON DELETE (lihat brief bagian 6):
--   user_id       -> CASCADE : pengajuan milik user ikut terhapus
--   portfolio_id  -> CASCADE : pengajuan atas portofolio ikut terhapus
--   competency_id -> CASCADE : pengajuan atas kompetensi ikut terhapus
--   validator_id  -> SET NULL: riwayat pengajuan tetap ada bila validator dihapus
--
-- USULAN CHECK: tepat satu dari portfolio_id / competency_id harus terisi.
-- Catatan: "validator harus ber-role validator" tidak bisa dijamin CHECK;
-- ditegakkan di service layer (catatan untuk Aldha).
CREATE TABLE validations (
    id            BIGSERIAL   PRIMARY KEY,
    user_id       BIGINT      NOT NULL,
    portfolio_id  BIGINT,
    competency_id BIGINT,
    validator_id  BIGINT,
    status        VARCHAR(30) NOT NULL,
    notes         TEXT,
    submitted_at  TIMESTAMPTZ,
    reviewed_at   TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_validations_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_validations_portfolio FOREIGN KEY (portfolio_id)
        REFERENCES portfolios (id) ON DELETE CASCADE,
    CONSTRAINT fk_validations_competency FOREIGN KEY (competency_id)
        REFERENCES competencies (id) ON DELETE CASCADE,
    CONSTRAINT fk_validations_validator FOREIGN KEY (validator_id)
        REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT chk_validations_status CHECK (
        status IN ('pending', 'approved', 'rejected', 'revision_required')
    ),
    CONSTRAINT chk_validations_single_target CHECK (
        num_nonnulls(portfolio_id, competency_id) = 1
    )
);

CREATE INDEX idx_validations_user_id ON validations (user_id);
CREATE INDEX idx_validations_portfolio_id ON validations (portfolio_id);
CREATE INDEX idx_validations_competency_id ON validations (competency_id);
CREATE INDEX idx_validations_validator_id ON validations (validator_id);
CREATE INDEX idx_validations_status ON validations (status);

CREATE TRIGGER trg_validations_set_updated_at
BEFORE UPDATE ON validations
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

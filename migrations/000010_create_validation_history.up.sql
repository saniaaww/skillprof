-- USULAN ON DELETE:
--   validation_id -> CASCADE : riwayat ikut terhapus bersama pengajuan
--   changed_by    -> RESTRICT: user yang pernah mengubah status tidak boleh dihapus
CREATE TABLE validation_history (
    id              BIGSERIAL   PRIMARY KEY,
    validation_id   BIGINT      NOT NULL,
    changed_by      BIGINT      NOT NULL,
    previous_status VARCHAR(30),
    new_status      VARCHAR(30) NOT NULL,
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_validation_history_validation FOREIGN KEY (validation_id)
        REFERENCES validations (id) ON DELETE CASCADE,
    CONSTRAINT fk_validation_history_changed_by FOREIGN KEY (changed_by)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT chk_validation_history_new_status CHECK (
        new_status IN ('pending', 'approved', 'rejected', 'revision_required')
    ),
    CONSTRAINT chk_validation_history_previous_status CHECK (
        previous_status IS NULL
        OR previous_status IN ('pending', 'approved', 'rejected', 'revision_required')
    )
);

CREATE INDEX idx_validation_history_validation_id
    ON validation_history (validation_id);
CREATE INDEX idx_validation_history_changed_by
    ON validation_history (changed_by);

-- USULAN ON DELETE:
--   users.id                -> CASCADE : kompetensi ikut terhapus bersama pemilik
--   competency_categories.id -> RESTRICT: kategori yang masih dipakai tidak boleh terhapus
CREATE TABLE competencies (
    id                BIGSERIAL    PRIMARY KEY,
    user_id           BIGINT       NOT NULL,
    category_id       BIGINT       NOT NULL,
    name              VARCHAR(150) NOT NULL,
    description       TEXT,
    proficiency_level VARCHAR(50),
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_competencies_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_competencies_category FOREIGN KEY (category_id)
        REFERENCES competency_categories (id) ON DELETE RESTRICT
);

CREATE INDEX idx_competencies_user_id ON competencies (user_id);
CREATE INDEX idx_competencies_category_id ON competencies (category_id);

CREATE TRIGGER trg_competencies_set_updated_at
BEFORE UPDATE ON competencies
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

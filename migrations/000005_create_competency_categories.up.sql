CREATE TABLE competency_categories (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_competency_categories_name UNIQUE (name)
);

CREATE TRIGGER trg_competency_categories_set_updated_at
BEFORE UPDATE ON competency_categories
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

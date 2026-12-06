-- USULAN ON DELETE: portfolio_id -> CASCADE (bukti milik portofolio).
CREATE TABLE portfolio_evidences (
    id            BIGSERIAL    PRIMARY KEY,
    portfolio_id  BIGINT       NOT NULL,
    title         VARCHAR(150) NOT NULL,
    description   TEXT,
    file_url      TEXT,
    evidence_type VARCHAR(50),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_portfolio_evidences_portfolio FOREIGN KEY (portfolio_id)
        REFERENCES portfolios (id) ON DELETE CASCADE
);

CREATE INDEX idx_portfolio_evidences_portfolio_id
    ON portfolio_evidences (portfolio_id);

CREATE TRIGGER trg_portfolio_evidences_set_updated_at
BEFORE UPDATE ON portfolio_evidences
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

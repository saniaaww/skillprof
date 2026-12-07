package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saniaaww/skillprof/app/model"
)

var (
	ErrEvidenceNotFound = errors.New("evidence not found")
)

type EvidenceRepository interface {
	Create(ctx context.Context, evidence *model.PortfolioEvidence) (*model.PortfolioEvidence, error)
	FindByPortfolioID(ctx context.Context, portfolioID int64) ([]model.PortfolioEvidence, error)
	FindByID(ctx context.Context, id int64) (*model.PortfolioEvidence, error)
	Update(ctx context.Context, evidence *model.PortfolioEvidence) (*model.PortfolioEvidence, error)
	Delete(ctx context.Context, id int64) error
}

type evidenceRepository struct {
	db *pgxpool.Pool
}

func NewEvidenceRepository(db *pgxpool.Pool) EvidenceRepository {
	return &evidenceRepository{
		db: db,
	}
}

const evidenceColumns = `
	id, portfolio_id, title, description, file_url, evidence_type, created_at, updated_at
`

// Create inserts a new evidence row.
func (r *evidenceRepository) Create(
	ctx context.Context,
	evidence *model.PortfolioEvidence,
) (*model.PortfolioEvidence, error) {
	query := `
		INSERT INTO portfolio_evidences (portfolio_id, title, description, file_url, evidence_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + evidenceColumns

	err := r.db.QueryRow(
		ctx,
		query,
		evidence.PortfolioID,
		evidence.Title,
		evidence.Description,
		evidence.FileURL,
		evidence.EvidenceType,
	).Scan(
		&evidence.ID,
		&evidence.PortfolioID,
		&evidence.Title,
		&evidence.Description,
		&evidence.FileURL,
		&evidence.EvidenceType,
		&evidence.CreatedAt,
		&evidence.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return evidence, nil
}

// FindByPortfolioID retrieves all evidence of a portfolio, oldest first.
func (r *evidenceRepository) FindByPortfolioID(
	ctx context.Context,
	portfolioID int64,
) ([]model.PortfolioEvidence, error) {
	query := `
		SELECT ` + evidenceColumns + `
		FROM portfolio_evidences
		WHERE portfolio_id = $1
		ORDER BY created_at, id
	`

	rows, err := r.db.Query(ctx, query, portfolioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	evidences := make([]model.PortfolioEvidence, 0)

	for rows.Next() {
		var evidence model.PortfolioEvidence

		if err := rows.Scan(
			&evidence.ID,
			&evidence.PortfolioID,
			&evidence.Title,
			&evidence.Description,
			&evidence.FileURL,
			&evidence.EvidenceType,
			&evidence.CreatedAt,
			&evidence.UpdatedAt,
		); err != nil {
			return nil, err
		}

		evidences = append(evidences, evidence)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return evidences, nil
}

// FindByID retrieves a single evidence row.
func (r *evidenceRepository) FindByID(
	ctx context.Context,
	id int64,
) (*model.PortfolioEvidence, error) {
	query := `
		SELECT ` + evidenceColumns + `
		FROM portfolio_evidences
		WHERE id = $1
	`

	evidence := &model.PortfolioEvidence{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&evidence.ID,
		&evidence.PortfolioID,
		&evidence.Title,
		&evidence.Description,
		&evidence.FileURL,
		&evidence.EvidenceType,
		&evidence.CreatedAt,
		&evidence.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrEvidenceNotFound
		}

		return nil, err
	}

	return evidence, nil
}

// Update modifies an existing evidence row.
func (r *evidenceRepository) Update(
	ctx context.Context,
	evidence *model.PortfolioEvidence,
) (*model.PortfolioEvidence, error) {
	query := `
		UPDATE portfolio_evidences
		SET title = $1, description = $2, file_url = $3, evidence_type = $4
		WHERE id = $5
		RETURNING ` + evidenceColumns

	err := r.db.QueryRow(
		ctx,
		query,
		evidence.Title,
		evidence.Description,
		evidence.FileURL,
		evidence.EvidenceType,
		evidence.ID,
	).Scan(
		&evidence.ID,
		&evidence.PortfolioID,
		&evidence.Title,
		&evidence.Description,
		&evidence.FileURL,
		&evidence.EvidenceType,
		&evidence.CreatedAt,
		&evidence.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrEvidenceNotFound
		}

		return nil, err
	}

	return evidence, nil
}

// Delete removes an evidence row.
func (r *evidenceRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `
		DELETE FROM portfolio_evidences
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrEvidenceNotFound
	}

	return nil
}

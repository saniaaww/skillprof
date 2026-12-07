package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saniaaww/skillprof/app/model"
)

var (
	ErrPortfolioNotFound = errors.New("portfolio not found")
)

type PortfolioRepository interface {
	Create(ctx context.Context, portfolio *model.Portfolio) (*model.Portfolio, error)
	FindAll(ctx context.Context, userID *int64, categoryID *int64, page, limit int) ([]model.Portfolio, int64, error)
	FindByID(ctx context.Context, id int64) (*model.Portfolio, error)
	Update(ctx context.Context, portfolio *model.Portfolio) (*model.Portfolio, error)
	Delete(ctx context.Context, id int64) error
	HasPendingValidation(ctx context.Context, portfolioID int64) (bool, error)
}

type portfolioRepository struct {
	db *pgxpool.Pool
}

func NewPortfolioRepository(db *pgxpool.Pool) PortfolioRepository {
	return &portfolioRepository{
		db: db,
	}
}

const portfolioColumns = `
	id, user_id, category_id, title, description,
	start_date, end_date, created_at, updated_at
`

func scanPortfolio(row pgx.Row) (*model.Portfolio, error) {
	portfolio := &model.Portfolio{}

	err := row.Scan(
		&portfolio.ID,
		&portfolio.UserID,
		&portfolio.CategoryID,
		&portfolio.Title,
		&portfolio.Description,
		&portfolio.StartDate,
		&portfolio.EndDate,
		&portfolio.CreatedAt,
		&portfolio.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return portfolio, nil
}

// Create inserts a new portfolio.
func (r *portfolioRepository) Create(
	ctx context.Context,
	portfolio *model.Portfolio,
) (*model.Portfolio, error) {
	query := `
		INSERT INTO portfolios (user_id, category_id, title, description, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + portfolioColumns

	return scanPortfolio(r.db.QueryRow(
		ctx,
		query,
		portfolio.UserID,
		portfolio.CategoryID,
		portfolio.Title,
		portfolio.Description,
		portfolio.StartDate,
		portfolio.EndDate,
	))
}

// FindAll retrieves portfolios with pagination.
// userID nil means all users (admin); categoryID nil means all categories.
func (r *portfolioRepository) FindAll(
	ctx context.Context,
	userID *int64,
	categoryID *int64,
	page, limit int,
) ([]model.Portfolio, int64, error) {
	offset := (page - 1) * limit

	query := `
		SELECT ` + portfolioColumns + `, COUNT(*) OVER() AS total
		FROM portfolios
		WHERE ($1::bigint IS NULL OR user_id = $1)
		  AND ($2::bigint IS NULL OR category_id = $2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, query, userID, categoryID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	portfolios := make([]model.Portfolio, 0)
	var total int64

	for rows.Next() {
		portfolio := &model.Portfolio{}

		if err := rows.Scan(
			&portfolio.ID,
			&portfolio.UserID,
			&portfolio.CategoryID,
			&portfolio.Title,
			&portfolio.Description,
			&portfolio.StartDate,
			&portfolio.EndDate,
			&portfolio.CreatedAt,
			&portfolio.UpdatedAt,
			&total,
		); err != nil {
			return nil, 0, err
		}

		portfolios = append(portfolios, *portfolio)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return portfolios, total, nil
}

// FindByID retrieves a single portfolio by ID.
func (r *portfolioRepository) FindByID(
	ctx context.Context,
	id int64,
) (*model.Portfolio, error) {
	query := `
		SELECT ` + portfolioColumns + `
		FROM portfolios
		WHERE id = $1
	`

	portfolio, err := scanPortfolio(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrPortfolioNotFound
		}

		return nil, err
	}

	return portfolio, nil
}

// Update modifies an existing portfolio.
func (r *portfolioRepository) Update(
	ctx context.Context,
	portfolio *model.Portfolio,
) (*model.Portfolio, error) {
	query := `
		UPDATE portfolios
		SET category_id = $1, title = $2, description = $3,
		    start_date = $4, end_date = $5
		WHERE id = $6
		RETURNING ` + portfolioColumns

	portfolio, err := scanPortfolio(r.db.QueryRow(
		ctx,
		query,
		portfolio.CategoryID,
		portfolio.Title,
		portfolio.Description,
		portfolio.StartDate,
		portfolio.EndDate,
		portfolio.ID,
	))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrPortfolioNotFound
		}

		return nil, err
	}

	return portfolio, nil
}

// Delete removes a portfolio.
func (r *portfolioRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `
		DELETE FROM portfolios
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrPortfolioNotFound
	}

	return nil
}

// HasPendingValidation reports whether the portfolio has a pending validation.
func (r *portfolioRepository) HasPendingValidation(
	ctx context.Context,
	portfolioID int64,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM validations
			WHERE portfolio_id = $1 AND status = 'pending'
		)
	`

	var exists bool
	if err := r.db.QueryRow(ctx, query, portfolioID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

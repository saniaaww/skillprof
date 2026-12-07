package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saniaaww/skillprof/app/model"
)

var (
	ErrCompetencyNotFound = errors.New("competency not found")
)

type CompetencyRepository interface {
	Create(ctx context.Context, competency *model.Competency) (*model.Competency, error)
	FindAll(ctx context.Context, userID *int64) ([]model.Competency, error)
	FindByID(ctx context.Context, id int64) (*model.Competency, error)
	Update(ctx context.Context, competency *model.Competency) (*model.Competency, error)
	Delete(ctx context.Context, id int64) error
	HasPendingValidation(ctx context.Context, competencyID int64) (bool, error)
}

type competencyRepository struct {
	db *pgxpool.Pool
}

func NewCompetencyRepository(db *pgxpool.Pool) CompetencyRepository {
	return &competencyRepository{
		db: db,
	}
}

const competencyColumns = `
	id, user_id, category_id, name, description, proficiency_level, created_at, updated_at
`

// Create inserts a new competency.
func (r *competencyRepository) Create(
	ctx context.Context,
	competency *model.Competency,
) (*model.Competency, error) {
	query := `
		INSERT INTO competencies (user_id, category_id, name, description, proficiency_level)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + competencyColumns

	err := r.db.QueryRow(
		ctx,
		query,
		competency.UserID,
		competency.CategoryID,
		competency.Name,
		competency.Description,
		competency.ProficiencyLevel,
	).Scan(
		&competency.ID,
		&competency.UserID,
		&competency.CategoryID,
		&competency.Name,
		&competency.Description,
		&competency.ProficiencyLevel,
		&competency.CreatedAt,
		&competency.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return competency, nil
}

// FindAll retrieves competencies, optionally scoped to one user.
// userID nil means all users (admin).
func (r *competencyRepository) FindAll(
	ctx context.Context,
	userID *int64,
) ([]model.Competency, error) {
	query := `
		SELECT ` + competencyColumns + `
		FROM competencies
		WHERE ($1::bigint IS NULL OR user_id = $1)
		ORDER BY created_at DESC, id DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	competencies := make([]model.Competency, 0)

	for rows.Next() {
		var competency model.Competency

		if err := rows.Scan(
			&competency.ID,
			&competency.UserID,
			&competency.CategoryID,
			&competency.Name,
			&competency.Description,
			&competency.ProficiencyLevel,
			&competency.CreatedAt,
			&competency.UpdatedAt,
		); err != nil {
			return nil, err
		}

		competencies = append(competencies, competency)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return competencies, nil
}

// FindByID retrieves a single competency.
func (r *competencyRepository) FindByID(
	ctx context.Context,
	id int64,
) (*model.Competency, error) {
	query := `
		SELECT ` + competencyColumns + `
		FROM competencies
		WHERE id = $1
	`

	competency := &model.Competency{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&competency.ID,
		&competency.UserID,
		&competency.CategoryID,
		&competency.Name,
		&competency.Description,
		&competency.ProficiencyLevel,
		&competency.CreatedAt,
		&competency.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCompetencyNotFound
		}

		return nil, err
	}

	return competency, nil
}

// Update modifies an existing competency.
func (r *competencyRepository) Update(
	ctx context.Context,
	competency *model.Competency,
) (*model.Competency, error) {
	query := `
		UPDATE competencies
		SET category_id = $1, name = $2, description = $3, proficiency_level = $4
		WHERE id = $5
		RETURNING ` + competencyColumns

	err := r.db.QueryRow(
		ctx,
		query,
		competency.CategoryID,
		competency.Name,
		competency.Description,
		competency.ProficiencyLevel,
		competency.ID,
	).Scan(
		&competency.ID,
		&competency.UserID,
		&competency.CategoryID,
		&competency.Name,
		&competency.Description,
		&competency.ProficiencyLevel,
		&competency.CreatedAt,
		&competency.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCompetencyNotFound
		}

		return nil, err
	}

	return competency, nil
}

// Delete removes a competency.
func (r *competencyRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `
		DELETE FROM competencies
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrCompetencyNotFound
	}

	return nil
}

// HasPendingValidation reports whether the competency has a pending validation.
func (r *competencyRepository) HasPendingValidation(
	ctx context.Context,
	competencyID int64,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM validations
			WHERE competency_id = $1 AND status = 'pending'
		)
	`

	var exists bool
	if err := r.db.QueryRow(ctx, query, competencyID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saniaaww/skillprof/app/model"
)

var (
	ErrCompetencyCategoryNotFound   = errors.New("competency category not found")
	ErrCompetencyCategoryNameExists = errors.New("competency category name already exists")
	ErrCompetencyCategoryInUse      = errors.New("competency category is still in use")
)

type CompetencyCategoryRepository interface {
	Create(ctx context.Context, category *model.CompetencyCategory) (*model.CompetencyCategory, error)
	FindAll(ctx context.Context) ([]model.CompetencyCategory, error)
	FindByID(ctx context.Context, id int64) (*model.CompetencyCategory, error)
	Update(ctx context.Context, category *model.CompetencyCategory) (*model.CompetencyCategory, error)
	Delete(ctx context.Context, id int64) error
}

type competencyCategoryRepository struct {
	db *pgxpool.Pool
}

func NewCompetencyCategoryRepository(db *pgxpool.Pool) CompetencyCategoryRepository {
	return &competencyCategoryRepository{
		db: db,
	}
}

// Create inserts a new competency category.
func (r *competencyCategoryRepository) Create(
	ctx context.Context,
	category *model.CompetencyCategory,
) (*model.CompetencyCategory, error) {
	query := `
		INSERT INTO competency_categories (name, description)
		VALUES ($1, $2)
		RETURNING id, name, description, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
	).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrCompetencyCategoryNameExists
		}

		return nil, err
	}

	return category, nil
}

// FindAll retrieves all competency categories ordered by name.
func (r *competencyCategoryRepository) FindAll(
	ctx context.Context,
) ([]model.CompetencyCategory, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM competency_categories
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.CompetencyCategory, 0)

	for rows.Next() {
		var category model.CompetencyCategory

		if err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
			&category.CreatedAt,
			&category.UpdatedAt,
		); err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

// FindByID retrieves a competency category using its ID.
func (r *competencyCategoryRepository) FindByID(
	ctx context.Context,
	id int64,
) (*model.CompetencyCategory, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM competency_categories
		WHERE id = $1
	`

	category := &model.CompetencyCategory{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCompetencyCategoryNotFound
		}

		return nil, err
	}

	return category, nil
}

// Update modifies an existing competency category.
func (r *competencyCategoryRepository) Update(
	ctx context.Context,
	category *model.CompetencyCategory,
) (*model.CompetencyCategory, error) {
	query := `
		UPDATE competency_categories
		SET name = $1, description = $2
		WHERE id = $3
		RETURNING id, name, description, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
		category.ID,
	).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCompetencyCategoryNotFound
		}

		if isUniqueViolation(err) {
			return nil, ErrCompetencyCategoryNameExists
		}

		return nil, err
	}

	return category, nil
}

// Delete removes a competency category.
func (r *competencyCategoryRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `
		DELETE FROM competency_categories
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return ErrCompetencyCategoryInUse
		}

		return err
	}

	if result.RowsAffected() == 0 {
		return ErrCompetencyCategoryNotFound
	}

	return nil
}

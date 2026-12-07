package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saniaaww/skillprof/app/model"
)

var ErrValidationNotFound = errors.New("validation not found")
var ErrValidationStateConflict = errors.New("validation status changed; reload and try again")

type ValidationRepository interface {
	Create(ctx context.Context, validation *model.Validation, changedBy int64) (*model.Validation, error)
	FindAll(ctx context.Context, ownerID *int64, status *string) ([]model.Validation, error)
	FindByID(ctx context.Context, id int64) (*model.Validation, error)
	Decide(ctx context.Context, id, validatorID int64, newStatus string, notes *string) (*model.Validation, error)
	Resubmit(ctx context.Context, id, ownerID int64) (*model.Validation, error)
	FindHistory(ctx context.Context, validationID int64) ([]model.ValidationHistory, error)
	HasPendingPortfolio(ctx context.Context, portfolioID int64) (bool, error)
	HasPendingCompetency(ctx context.Context, competencyID int64) (bool, error)
}

type validationRepository struct {
	db *pgxpool.Pool
}

func NewValidationRepository(db *pgxpool.Pool) ValidationRepository {
	return &validationRepository{db: db}
}

const validationColumns = `
	id, user_id, portfolio_id, competency_id, validator_id, status,
	notes, submitted_at, reviewed_at, created_at, updated_at
`

func scanValidation(row pgx.Row) (*model.Validation, error) {
	var v model.Validation
	err := row.Scan(
		&v.ID, &v.UserID, &v.PortfolioID, &v.CompetencyID, &v.ValidatorID,
		&v.Status, &v.Notes, &v.SubmittedAt, &v.ReviewedAt, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// Create and its initial history row are committed atomically.
func (r *validationRepository) Create(
	ctx context.Context, v *model.Validation, changedBy int64,
) (*model.Validation, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO validations
			(user_id, portfolio_id, competency_id, status, submitted_at)
		VALUES ($1, $2, $3, 'pending', CURRENT_TIMESTAMP)
		RETURNING ` + validationColumns

	created, err := scanValidation(tx.QueryRow(
		ctx, query, v.UserID, v.PortfolioID, v.CompetencyID,
	))
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO validation_history
			(validation_id, changed_by, previous_status, new_status, notes)
		VALUES ($1, $2, NULL, 'pending', NULL)
	`, created.ID, changedBy)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil
}

func (r *validationRepository) FindAll(
	ctx context.Context, ownerID *int64, status *string,
) ([]model.Validation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+validationColumns+`
		FROM validations
		WHERE ($1::bigint IS NULL OR user_id = $1)
		  AND ($2::varchar IS NULL OR status = $2)
		ORDER BY created_at DESC, id DESC
	`, ownerID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Validation, 0)
	for rows.Next() {
		v, err := scanValidation(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *v)
	}
	return items, rows.Err()
}

func (r *validationRepository) FindByID(ctx context.Context, id int64) (*model.Validation, error) {
	v, err := scanValidation(r.db.QueryRow(ctx,
		`SELECT `+validationColumns+` FROM validations WHERE id = $1`, id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrValidationNotFound
	}
	return v, err
}

// Decide locks the row and writes the status change plus history in one transaction.
func (r *validationRepository) Decide(
	ctx context.Context, id, validatorID int64, newStatus string, notes *string,
) (*model.Validation, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	current, err := scanValidation(tx.QueryRow(ctx,
		`SELECT `+validationColumns+` FROM validations WHERE id = $1 FOR UPDATE`, id,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrValidationNotFound
	}
	if err != nil {
		return nil, err
	}
	if !validValidationTransition(current.Status, newStatus) {
		return nil, ErrValidationStateConflict
	}

	updated, err := scanValidation(tx.QueryRow(ctx, `
		UPDATE validations
		SET status = $1, notes = $2, validator_id = $3,
		    reviewed_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING `+validationColumns,
		newStatus, notes, validatorID, id,
	))
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO validation_history
			(validation_id, changed_by, previous_status, new_status, notes)
		VALUES ($1, $2, $3, $4, $5)
	`, id, validatorID, current.Status, newStatus, notes)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return updated, nil
}

func validValidationTransition(from, to string) bool {
	switch from {
	case model.ValidationStatusPending:
		return to == model.ValidationStatusApproved ||
			to == model.ValidationStatusRejected ||
			to == model.ValidationStatusRevisionRequired
	case model.ValidationStatusRevisionRequired:
		return to == model.ValidationStatusPending
	default:
		return false
	}
}

// Resubmit moves a revision_required submission back to pending and records
// the transition atomically.
func (r *validationRepository) Resubmit(
	ctx context.Context, id, ownerID int64,
) (*model.Validation, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	current, err := scanValidation(tx.QueryRow(ctx,
		`SELECT `+validationColumns+` FROM validations WHERE id = $1 AND user_id = $2 FOR UPDATE`,
		id, ownerID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrValidationNotFound
	}
	if err != nil {
		return nil, err
	}
	if current.Status != model.ValidationStatusRevisionRequired {
		return nil, ErrValidationStateConflict
	}

	updated, err := scanValidation(tx.QueryRow(ctx, `
		UPDATE validations
		SET status = 'pending', validator_id = NULL, notes = NULL,
		    submitted_at = CURRENT_TIMESTAMP, reviewed_at = NULL
		WHERE id = $1
		RETURNING `+validationColumns, id,
	))
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO validation_history
			(validation_id, changed_by, previous_status, new_status, notes)
		VALUES ($1, $2, $3, 'pending', NULL)
	`, id, ownerID, current.Status)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *validationRepository) FindHistory(
	ctx context.Context, validationID int64,
) ([]model.ValidationHistory, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, validation_id, changed_by, previous_status,
		       new_status, notes, created_at
		FROM validation_history
		WHERE validation_id = $1
		ORDER BY created_at ASC, id ASC
	`, validationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.ValidationHistory, 0)
	for rows.Next() {
		var h model.ValidationHistory
		if err := rows.Scan(
			&h.ID, &h.ValidationID, &h.ChangedBy, &h.PreviousStatus,
			&h.NewStatus, &h.Notes, &h.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (r *validationRepository) HasPendingPortfolio(ctx context.Context, portfolioID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM validations
			WHERE portfolio_id = $1 AND status = 'pending'
		)
	`, portfolioID).Scan(&exists)
	return exists, err
}

func (r *validationRepository) HasPendingCompetency(ctx context.Context, competencyID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM validations
			WHERE competency_id = $1 AND status = 'pending'
		)
	`, competencyID).Scan(&exists)
	return exists, err
}

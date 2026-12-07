package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saniaaww/skillprof/app/model"
)

// TestCompetencyRepositoryIntegration runs only when TEST_DATABASE_URL is set.
func TestCompetencyRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	repo := NewCompetencyRepository(pool)

	unique := time.Now().Format("150405.000000000")

	var categoryID int64
	if err := pool.QueryRow(ctx,
		`SELECT id FROM competency_categories WHERE name = 'Programming'`).Scan(&categoryID); err != nil {
		t.Fatalf("seeded competency category missing: %v", err)
	}

	var userID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password, role_id)
		 VALUES ('Competency', 'competency-' || $1 || '@test.local', 'x',
		         (SELECT id FROM roles WHERE name = 'student'))
		 RETURNING id`, unique,
	).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)

	level := model.ProficiencyAdvanced

	// Create
	created, err := repo.Create(ctx, &model.Competency{
		UserID:           userID,
		CategoryID:       categoryID,
		Name:             "Go Programming",
		ProficiencyLevel: &level,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM competencies WHERE id = $1`, created.ID)

	if created.ID <= 0 {
		t.Fatalf("Create: expected ID, got %d", created.ID)
	}

	if created.ProficiencyLevel == nil || *created.ProficiencyLevel != "advanced" {
		t.Fatalf("Create: unexpected proficiency %v", created.ProficiencyLevel)
	}

	// FindAll scoped to user
	all, err := repo.FindAll(ctx, &userID)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}

	found := false
	for _, competency := range all {
		if competency.ID == created.ID {
			found = true
		}
	}

	if !found {
		t.Fatalf("FindAll: created competency missing")
	}

	// FindAll unscoped (admin)
	allUnscoped, err := repo.FindAll(ctx, nil)
	if err != nil {
		t.Fatalf("FindAll unscoped: %v", err)
	}

	foundUnscoped := false
	for _, competency := range allUnscoped {
		if competency.ID == created.ID {
			foundUnscoped = true
		}
	}

	if !foundUnscoped {
		t.Fatalf("FindAll unscoped: created competency missing")
	}

	// FindByID
	foundByID, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if foundByID.Name != "Go Programming" {
		t.Fatalf("FindByID: unexpected name %q", foundByID.Name)
	}

	// Update
	updated, err := repo.Update(ctx, &model.Competency{
		ID:         created.ID,
		CategoryID: categoryID,
		Name:       "Go Expert",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Name != "Go Expert" {
		t.Fatalf("Update: unexpected name %q", updated.Name)
	}

	// HasPendingValidation false, then true after inserting pending validation
	pending, err := repo.HasPendingValidation(ctx, created.ID)
	if err != nil {
		t.Fatalf("HasPendingValidation: %v", err)
	}

	if pending {
		t.Fatalf("HasPendingValidation: expected false")
	}

	var validationID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO validations (user_id, competency_id, status)
		 VALUES ($1, $2, 'pending') RETURNING id`,
		userID, created.ID,
	).Scan(&validationID); err != nil {
		t.Fatalf("insert validation: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM validations WHERE id = $1`, validationID)

	pending, err = repo.HasPendingValidation(ctx, created.ID)
	if err != nil {
		t.Fatalf("HasPendingValidation: %v", err)
	}

	if !pending {
		t.Fatalf("HasPendingValidation: expected true")
	}

	// Delete after removing validation
	if _, err := pool.Exec(ctx, `DELETE FROM validations WHERE id = $1`, validationID); err != nil {
		t.Fatalf("cleanup validation: %v", err)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if err := repo.Delete(ctx, created.ID); !errors.Is(err, ErrCompetencyNotFound) {
		t.Fatalf("Delete again: expected ErrCompetencyNotFound, got %v", err)
	}
}

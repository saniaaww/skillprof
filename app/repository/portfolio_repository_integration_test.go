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

// TestPortfolioRepositoryIntegration runs only when TEST_DATABASE_URL is set.
func TestPortfolioRepositoryIntegration(t *testing.T) {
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

	repo := NewPortfolioRepository(pool)

	unique := time.Now().Format("150405.000000000")

	// Seeded category "Academic" and role "student" must exist.
	var academicID int64
	if err := pool.QueryRow(ctx,
		`SELECT id FROM categories WHERE name = 'Academic'`).Scan(&academicID); err != nil {
		t.Fatalf("seeded category missing: %v", err)
	}

	var userID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password, role_id)
		 VALUES ('Integration', 'portfolio-' || $1 || '@test.local', 'x',
		         (SELECT id FROM roles WHERE name = 'student'))
		 RETURNING id`, unique,
	).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)

	// Create
	created, err := repo.Create(ctx, &model.Portfolio{
		UserID:     userID,
		CategoryID: academicID,
		Title:      "Integration Portfolio",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM portfolios WHERE id = $1`, created.ID)

	if created.ID <= 0 {
		t.Fatalf("Create: expected ID, got %d", created.ID)
	}

	// FindByID
	found, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if found.Title != "Integration Portfolio" {
		t.Fatalf("FindByID: unexpected title %q", found.Title)
	}

	// FindAll scoped by user
	all, total, err := repo.FindAll(ctx, &userID, nil, 1, 10)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}

	if total < 1 {
		t.Fatalf("FindAll: expected at least 1 row, got %d", total)
	}

	foundInList := false
	for _, portfolio := range all {
		if portfolio.ID == created.ID {
			foundInList = true
		}
	}

	if !foundInList {
		t.Fatalf("FindAll: created portfolio missing from result")
	}

	// FindAll filtered by category (wrong category yields zero rows for this user)
	_, total, err = repo.FindAll(ctx, &userID, int64Ptr(academicID+99999), 1, 10)
	if err != nil {
		t.Fatalf("FindAll filtered: %v", err)
	}

	if total != 0 {
		t.Fatalf("FindAll filtered: expected 0 rows, got %d", total)
	}

	// Update
	updated, err := repo.Update(ctx, &model.Portfolio{
		ID:         created.ID,
		CategoryID: academicID,
		Title:      "Renamed Portfolio",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Title != "Renamed Portfolio" {
		t.Fatalf("Update: unexpected title %q", updated.Title)
	}

	// HasPendingValidation: false
	pending, err := repo.HasPendingValidation(ctx, created.ID)
	if err != nil {
		t.Fatalf("HasPendingValidation: %v", err)
	}

	if pending {
		t.Fatalf("HasPendingValidation: expected false")
	}

	// Insert pending validation -> HasPendingValidation true
	var validationID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO validations (user_id, portfolio_id, status)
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

	if err := repo.Delete(ctx, created.ID); !errors.Is(err, ErrPortfolioNotFound) {
		t.Fatalf("Delete again: expected ErrPortfolioNotFound, got %v", err)
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}

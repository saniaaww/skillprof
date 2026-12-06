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

// TestCategoryRepositoryIntegration runs only when TEST_DATABASE_URL is set.
//
//	$env:TEST_DATABASE_URL = "postgres://user:pass@localhost:5432/skillprof_migtest?sslmode=disable"
//	go test ./app/repository/ -run TestCategoryRepositoryIntegration -v
func TestCategoryRepositoryIntegration(t *testing.T) {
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

	repo := NewCategoryRepository(pool)
	unique := "Integration " + time.Now().Format("150405")

	// Create
	created, err := repo.Create(ctx, &model.Category{
		Name: unique,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if created.ID <= 0 {
		t.Fatalf("Create: expected ID, got %d", created.ID)
	}

	// FindByID
	found, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if found.Name != unique {
		t.Fatalf("FindByID: expected %q, got %q", unique, found.Name)
	}

	// FindAll contains the new category
	all, err := repo.FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}

	seen := false
	for _, category := range all {
		if category.ID == created.ID {
			seen = true
		}
	}

	if !seen {
		t.Fatalf("FindAll: created category not found in result")
	}

	// Update
	updatedName := unique + "-updated"
	updated, err := repo.Update(ctx, &model.Category{
		ID:   created.ID,
		Name: updatedName,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Name != updatedName {
		t.Fatalf("Update: expected %q, got %q", updatedName, updated.Name)
	}

	// Delete
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = repo.FindByID(ctx, created.ID)
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("FindByID after delete: expected ErrCategoryNotFound, got %v", err)
	}

	// Delete again -> not found
	if err := repo.Delete(ctx, created.ID); !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("Delete again: expected ErrCategoryNotFound, got %v", err)
	}

	// Duplicate name -> ErrCategoryNameExists
	if _, err := repo.Create(ctx, &model.Category{Name: "Academic"}); !errors.Is(err, ErrCategoryNameExists) {
		t.Fatalf("duplicate name: expected ErrCategoryNameExists, got %v", err)
	}

	// FK restrict: deleting seeded "Academic" while a portfolio uses it fails.
	// Reference a portfolio to Academic first.
	var academicID int64
	if err := pool.QueryRow(ctx,
		`SELECT id FROM categories WHERE name = 'Academic'`).Scan(&academicID); err != nil {
		t.Fatalf("seeded Academic missing: %v", err)
	}

	userID := mustCreateIntegrationUser(t, ctx, pool)

	var portfolioID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO portfolios (user_id, category_id, title)
		 VALUES ($1, $2, $3) RETURNING id`,
		userID, academicID, "Integration Portfolio "+unique,
	).Scan(&portfolioID); err != nil {
		t.Fatalf("insert portfolio: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM portfolios WHERE id = $1`, portfolioID)
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)

	if err := repo.Delete(ctx, academicID); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("delete used category: expected ErrCategoryInUse, got %v", err)
	}

	// Competency category repository behaves the same way.
	compRepo := NewCompetencyCategoryRepository(pool)
	compName := "Integration Comp " + time.Now().Format("150405")

	comp, err := compRepo.Create(ctx, &model.CompetencyCategory{Name: compName})
	if err != nil {
		t.Fatalf("Comp Create: %v", err)
	}

	if err := compRepo.Delete(ctx, comp.ID); err != nil {
		t.Fatalf("Comp Delete: %v", err)
	}

	if _, err := compRepo.Create(ctx, &model.CompetencyCategory{Name: "Programming"}); !errors.Is(err, ErrCompetencyCategoryNameExists) {
		t.Fatalf("comp duplicate: expected ErrCompetencyCategoryNameExists, got %v", err)
	}
}

func mustCreateIntegrationUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int64 {
	t.Helper()

	var id int64
	err := pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password, role_id)
		 VALUES ('Integration', 'integration-' || clock_timestamp() || '@test.local', 'x',
		         (SELECT id FROM roles WHERE name = 'student'))
		 RETURNING id`,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}

	return id
}

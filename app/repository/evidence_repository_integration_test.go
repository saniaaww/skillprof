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

// TestEvidenceRepositoryIntegration runs only when TEST_DATABASE_URL is set.
func TestEvidenceRepositoryIntegration(t *testing.T) {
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

	repo := NewEvidenceRepository(pool)

	unique := time.Now().Format("150405.000000000")

	var academicID int64
	if err := pool.QueryRow(ctx,
		`SELECT id FROM categories WHERE name = 'Academic'`).Scan(&academicID); err != nil {
		t.Fatalf("seeded category missing: %v", err)
	}

	var userID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password, role_id)
		 VALUES ('Evidence', 'evidence-' || $1 || '@test.local', 'x',
		         (SELECT id FROM roles WHERE name = 'student'))
		 RETURNING id`, unique,
	).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)

	var portfolioID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO portfolios (user_id, category_id, title)
		 VALUES ($1, $2, 'Evidence Portfolio') RETURNING id`,
		userID, academicID,
	).Scan(&portfolioID); err != nil {
		t.Fatalf("insert portfolio: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM portfolios WHERE id = $1`, portfolioID)

	evidenceType := model.EvidenceTypeCertificate
	fileURL := "https://example.com/cert.pdf"

	// Create
	created, err := repo.Create(ctx, &model.PortfolioEvidence{
		PortfolioID:  portfolioID,
		Title:        "Sertifikat",
		FileURL:      &fileURL,
		EvidenceType: &evidenceType,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer pool.Exec(ctx, `DELETE FROM portfolio_evidences WHERE id = $1`, created.ID)

	if created.ID <= 0 {
		t.Fatalf("Create: expected ID, got %d", created.ID)
	}

	if created.EvidenceType == nil || *created.EvidenceType != "certificate" {
		t.Fatalf("Create: unexpected evidence type %v", created.EvidenceType)
	}

	// FindByPortfolioID
	list, err := repo.FindByPortfolioID(ctx, portfolioID)
	if err != nil {
		t.Fatalf("FindByPortfolioID: %v", err)
	}

	if len(list) != 1 {
		t.Fatalf("FindByPortfolioID: expected 1 evidence, got %d", len(list))
	}

	// FindByID
	found, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	if found.Title != "Sertifikat" {
		t.Fatalf("FindByID: unexpected title %q", found.Title)
	}

	// Update
	updated, err := repo.Update(ctx, &model.PortfolioEvidence{
		ID:           created.ID,
		Title:        "Sertifikat Baru",
		FileURL:      &fileURL,
		EvidenceType: &evidenceType,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Title != "Sertifikat Baru" {
		t.Fatalf("Update: unexpected title %q", updated.Title)
	}

	// Delete
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if err := repo.Delete(ctx, created.ID); !errors.Is(err, ErrEvidenceNotFound) {
		t.Fatalf("Delete again: expected ErrEvidenceNotFound, got %v", err)
	}

	// FindByID after delete
	_, err = repo.FindByID(ctx, created.ID)
	if !errors.Is(err, ErrEvidenceNotFound) {
		t.Fatalf("FindByID after delete: expected ErrEvidenceNotFound, got %v", err)
	}
}

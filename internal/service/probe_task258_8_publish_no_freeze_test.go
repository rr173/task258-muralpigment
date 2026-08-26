package service

import (
	"task258-muralpigment/internal/store"

	"path/filepath"

	"errors"
	"testing"

	"task258-muralpigment/internal/model"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return New(s)
}

const validGeom = `[[0,0],[10,0],[5,10]]`
const selfIntersectGeom = `[[0,0],[10,10],[10,0],[0,10]]`

func TestPublishRequiresFrozenVersion(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("未冻结发布", "north-wall")
	if err != nil {
		t.Fatal(err)
	}
	reg, _, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddStratum(reg.ID, "A", 0, 0, 1, "red", "mineral", "sharp"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AdvanceProject(p.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.MarkRegionReviewed(reg.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.AdvanceProject(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateVersion(p.ID, "draft-only"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AdvanceProject(p.ID); !errors.Is(err, model.ErrIllegalTransition) {
		t.Fatalf("publish without frozen version must fail, got %v", err)
	}
}

package service

import (
	"task258-muralpigment/internal/store"

	"path/filepath"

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

func TestZOrderViolationDetected(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("z序矛盾", "east-wall")
	if err != nil {
		t.Fatal(err)
	}
	reg, _, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	a, err := svc.AddStratum(reg.ID, "A", 2, 2, 3, "red", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.AddStratum(reg.ID, "B", 0, 0, 1, "blue", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateContact(reg.ID, a.ID, b.ID, model.ContactCovers, ""); err != nil {
		t.Fatal(err)
	}
	rep, err := svc.VerifyRegionOrder(reg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ZOrderConsistent {
		t.Fatalf("z_order violation must be flagged via service report, got %+v", rep)
	}
	if len(rep.ZOrderViolations) == 0 {
		t.Fatal("expected z_order violation details")
	}
}

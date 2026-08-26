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

func TestVerifyRegionOrderDetectsCoverCycle(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("覆盖成环", "east-wall")
	if err != nil {
		t.Fatal(err)
	}
	reg, _, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	a, err := svc.AddStratum(reg.ID, "A", 0, 0, 1, "red", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.AddStratum(reg.ID, "B", 1, 1, 2, "blue", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	c, err := svc.AddStratum(reg.ID, "C", 2, 2, 3, "green", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateContact(reg.ID, a.ID, b.ID, model.ContactCovers, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateContact(reg.ID, b.ID, c.ID, model.ContactCovers, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateContact(reg.ID, c.ID, a.ID, model.ContactCovers, ""); err != nil {
		t.Fatal(err)
	}
	rep, err := svc.VerifyRegionOrder(reg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.HasCycle {
		t.Fatalf("cover cycle must be detected, got %+v", rep)
	}
}

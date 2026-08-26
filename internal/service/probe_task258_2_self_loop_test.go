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

func TestCreateContactRejectsSelfLoop(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("自环接触", "west-wall")
	if err != nil {
		t.Fatal(err)
	}
	reg, _, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	s, err := svc.AddStratum(reg.ID, "A", 0, 0, 1, "red", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateContact(reg.ID, s.ID, s.ID, model.ContactCovers, ""); !errors.Is(err, model.ErrContactSelfLoop) {
		t.Fatalf("self-loop contact must be rejected, got %v", err)
	}
}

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

func TestImportRejectsSelfIntersectingPolygon(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("自交边界", "west-wall")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.ImportRegion(p.ID, "bad", "grid1", selfIntersectGeom); !errors.Is(err, model.ErrBoundarySelfIntersect) {
		t.Fatalf("self-intersecting polygon must be rejected, got %v", err)
	}
	if _, _, err := svc.ImportRegion(p.ID, "good", "grid1", validGeom); err != nil {
		t.Fatalf("valid polygon must import, got %v", err)
	}
}

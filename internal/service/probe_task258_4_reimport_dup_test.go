package service

import (
	"task258-muralpigment/internal/store"

	"path/filepath"

	"testing"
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

func TestRegionReimportIsIdempotent(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("幂等导入", "south-wall")
	if err != nil {
		t.Fatal(err)
	}
	r1, inserted1, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	if !inserted1 {
		t.Fatal("first import must insert")
	}
	r2, inserted2, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	if inserted2 {
		t.Fatal("reimport must not insert duplicate row")
	}
	if r1.ID != r2.ID {
		t.Fatalf("reimport must return same region id, got %s vs %s", r1.ID, r2.ID)
	}
	regions, err := svc.ListRegions(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(regions) != 1 {
		t.Fatalf("expected 1 region after reimport, got %d", len(regions))
	}
}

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

func TestAdjudicateRejectsMissingUnit(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("缺单位裁决", "north-wall")
	if err != nil {
		t.Fatal(err)
	}
	reg, _, err := svc.ImportRegion(p.ID, "R1", "grid1", validGeom)
	if err != nil {
		t.Fatal(err)
	}
	ver, err := svc.CreateVersion(p.ID, "v1")
	if err != nil {
		t.Fatal(err)
	}
	st, err := svc.AddStratum(reg.ID, "A", 0, 0, 1, "red", "mineral", "sharp")
	if err != nil {
		t.Fatal(err)
	}
	f := model.ElementFeature{
		ID:        model.NewID("ftr"),
		StratumID: st.ID,
		Element:   "Hg",
		WeightPct: 5,
		Unit:      "",
		Method:    "XRF",
		CreatedAt: model.NowMillis(),
	}
	if err := svc.Store().CreateFeature(f); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AdjudicateStratum(st.ID, ver.ID); !errors.Is(err, model.ErrFeatureUnitMissing) {
		t.Fatalf("missing unit must reject adjudication, got %v", err)
	}
}

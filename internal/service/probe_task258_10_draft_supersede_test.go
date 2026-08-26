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

func TestDraftVersionCannotSupersede(t *testing.T) {
	svc := newTestService(t)
	p, err := svc.CreateProject("草稿替代", "west-wall")
	if err != nil {
		t.Fatal(err)
	}
	ver, err := svc.CreateVersion(p.ID, "draft")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SupersedeVersion(ver.ID); !errors.Is(err, model.ErrIllegalTransition) {
		t.Fatalf("draft version must not be superseded, got %v", err)
	}
	frozen, err := svc.CreateVersion(p.ID, "to-freeze")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.FreezeVersion(frozen.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.SupersedeVersion(frozen.ID); err != nil {
		t.Fatalf("frozen version should be superseded, got %v", err)
	}
}

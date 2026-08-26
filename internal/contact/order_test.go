package contact

import (
	"testing"

	"task258-muralpigment/internal/model"
)

// TestVerifyOrderDAG 验证正常覆盖偏序：A 覆盖 B、B 覆盖 C，不应成环且 z_order 一致。
func TestVerifyOrderDAG(t *testing.T) {
	strata := []model.Stratum{
		{ID: "A", ZOrder: 0},
		{ID: "B", ZOrder: 1},
		{ID: "C", ZOrder: 2},
	}
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
		{ID: "c2", UpperStratumID: "B", LowerStratumID: "C", Kind: model.ContactCovers},
	}
	rep := VerifyOrder("r1", rels, strata)
	if rep.HasCycle {
		t.Fatalf("unexpected cycle in DAG: %+v", rep)
	}
	if !rep.ZOrderConsistent {
		t.Fatalf("expected z_order consistent, got %+v", rep)
	}
	if rep.CoversEdges != 2 {
		t.Fatalf("expected 2 covers edges, got %d", rep.CoversEdges)
	}
}

// TestVerifyOrderCycle 验证覆盖成环被检测：A 覆盖 B、B 覆盖 C、C 覆盖 A。
func TestVerifyOrderCycle(t *testing.T) {
	strata := []model.Stratum{
		{ID: "A", ZOrder: 0},
		{ID: "B", ZOrder: 1},
		{ID: "C", ZOrder: 2},
	}
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
		{ID: "c2", UpperStratumID: "B", LowerStratumID: "C", Kind: model.ContactCovers},
		{ID: "c3", UpperStratumID: "C", LowerStratumID: "A", Kind: model.ContactCovers},
	}
	rep := VerifyOrder("r2", rels, strata)
	if !rep.HasCycle {
		t.Fatalf("expected cycle detected, got %+v", rep)
	}
}

// TestVerifyOrderSelfLoop 验证自环被拒绝。
func TestVerifyOrderSelfLoop(t *testing.T) {
	strata := []model.Stratum{{ID: "A", ZOrder: 0}}
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "A", Kind: model.ContactCovers},
	}
	rep := VerifyOrder("r3", rels, strata)
	if len(rep.SelfLoops) != 1 {
		t.Fatalf("expected 1 self-loop, got %+v", rep.SelfLoops)
	}
}

// TestDetectConflicts 验证同一对层上的 covers/intrudes 矛盾被识别。
func TestDetectConflicts(t *testing.T) {
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
		{ID: "c2", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactIntrudes},
	}
	conflicts := DetectConflicts(rels)
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}
}

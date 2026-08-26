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

// TestVerifyOrderZOrderViolation 验证「浅上深下」违规被识别：
// 上层 z_order 反而大于下层（上层更深），应标出 z_order 不一致。
// 这正是研究者登记的矛盾：偏序指向浅覆盖深，但深度序与覆盖方向相反。
func TestVerifyOrderZOrderViolation(t *testing.T) {
	strata := []model.Stratum{
		{ID: "A", ZOrder: 2}, // 上层却更「深」（z_order 更大）
		{ID: "B", ZOrder: 1},
	}
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
	}
	rep := VerifyOrder("rv1", rels, strata)
	if rep.ZOrderConsistent {
		t.Fatalf("expected z_order inconsistent for upper-deeper-than-lower, got %+v", rep)
	}
	if len(rep.ZOrderViolations) != 1 {
		t.Fatalf("expected 1 z_order violation, got %d (%+v)", len(rep.ZOrderViolations), rep.ZOrderViolations)
	}
	// 同样适用于 intrudes 关系（同为有向、参与偏序）。
	rels[0].Kind = model.ContactIntrudes
	rels[0].ID = "c2"
	rep = VerifyOrder("rv1", rels, strata)
	if rep.ZOrderConsistent {
		t.Fatalf("expected z_order inconsistent for intrudes edge, got %+v", rep)
	}
}

// TestVerifyOrderZOrderEqualRejected 验证上层 z_order 等于下层也属违规
// （严格浅于：相等无法区分深浅序，按矛盾处理）。
func TestVerifyOrderZOrderEqualRejected(t *testing.T) {
	strata := []model.Stratum{
		{ID: "A", ZOrder: 1},
		{ID: "B", ZOrder: 1},
	}
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
	}
	rep := VerifyOrder("rv2", rels, strata)
	if rep.ZOrderConsistent {
		t.Fatalf("expected z_order inconsistent for equal z, got %+v", rep)
	}
	if len(rep.ZOrderViolations) != 1 {
		t.Fatalf("expected 1 z_order violation, got %d", len(rep.ZOrderViolations))
	}
}

// TestVerifyOrderNormalChainConsistent 验证正常多链路仍可通过：
// A(0) 覆盖 B(1) 覆盖 C(2)，分叉覆盖 D(1)->E(3)，全部满足浅上深下。
func TestVerifyOrderNormalChainConsistent(t *testing.T) {
	strata := []model.Stratum{
		{ID: "A", ZOrder: 0},
		{ID: "B", ZOrder: 1},
		{ID: "C", ZOrder: 2},
		{ID: "D", ZOrder: 1},
		{ID: "E", ZOrder: 3},
	}
	rels := []model.ContactRelation{
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
		{ID: "c2", UpperStratumID: "B", LowerStratumID: "C", Kind: model.ContactCovers},
		{ID: "c3", UpperStratumID: "D", LowerStratumID: "E", Kind: model.ContactIntrudes},
	}
	rep := VerifyOrder("rv3", rels, strata)
	if rep.HasCycle {
		t.Fatalf("unexpected cycle in normal chain: %+v", rep)
	}
	if !rep.ZOrderConsistent {
		t.Fatalf("expected z_order consistent for normal chain, got %+v", rep.ZOrderViolations)
	}
	if len(rep.ZOrderViolations) != 0 {
		t.Fatalf("expected no z_order violations, got %+v", rep.ZOrderViolations)
	}
	if rep.CoversEdges != 2 || rep.IntrudesEdges != 1 {
		t.Fatalf("edge counts mismatch: covers=%d intrudes=%d", rep.CoversEdges, rep.IntrudesEdges)
	}
}

// TestVerifyOrderZOrderUnknownStrataIgnored 验证接触关系引用未登记层时，
// 缺失 z_order 的边不产生误报（无法比较时不判违规，仅能比较的正常边照常检查）。
func TestVerifyOrderZOrderUnknownStrataIgnored(t *testing.T) {
	strata := []model.Stratum{
		{ID: "A", ZOrder: 0},
		{ID: "B", ZOrder: 1},
	}
	rels := []model.ContactRelation{
		// 正常边：A(0) 覆盖 B(1)，一致。
		{ID: "c1", UpperStratumID: "A", LowerStratumID: "B", Kind: model.ContactCovers},
		// 引入未登记层 X 的边：无法比较，不应误报。
		{ID: "c2", UpperStratumID: "X", LowerStratumID: "A", Kind: model.ContactCovers},
	}
	rep := VerifyOrder("rv4", rels, strata)
	if !rep.ZOrderConsistent {
		t.Fatalf("expected z_order consistent when unknown strata referenced, got %+v", rep.ZOrderViolations)
	}
}

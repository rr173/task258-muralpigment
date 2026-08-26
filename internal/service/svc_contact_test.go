package service

import (
	"path/filepath"
	"testing"

	"task258-muralpigment/internal/model"
	"task258-muralpigment/internal/store"
)

// newTestStore 构建一个基于临时文件的 SQLite 存储，测试结束自动清理。
func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "muralpigment_test.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// seedTwoStrataRegion 建一个项目+区域+两层颜料，返回区域与上下层。
// upperZ/lowerZ 决定两层 z_order，用于构造一致或矛盾的深度序。
func seedTwoStrataRegion(t *testing.T, svc *Service, upperZ, lowerZ int) (regionID, upperID, lowerID string) {
	t.Helper()
	proj, err := svc.CreateProject("复核项目", "洞窟北壁")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	geom := `[[0,0],[10,0],[10,8],[0,8]]`
	reg, _, err := svc.ImportRegion(proj.ID, "区域A", "0-50um", geom)
	if err != nil {
		t.Fatalf("import region: %v", err)
	}
	regionID = reg.ID
	upper, err := svc.AddStratum(reg.ID, "上层", upperZ, 0, 10, "蓝", "石青", "硬边")
	if err != nil {
		t.Fatalf("add upper stratum: %v", err)
	}
	lower, err := svc.AddStratum(reg.ID, "下层", lowerZ, 10, 20, "无色", "树脂清漆", "渐变")
	if err != nil {
		t.Fatalf("add lower stratum: %v", err)
	}
	return regionID, upper.ID, lower.ID
}

// TestVerifyRegionOrderZOrderViolation 验证端到端的 z_order 一致性：
// 研究者登记「上层覆盖下层」，但上层 z_order 反而更大（更深处），
// 偏序验证必须标出矛盾，而非伪装成一致。这锁定原 bug 的修复。
func TestVerifyRegionOrderZOrderViolation(t *testing.T) {
	svc := New(newTestStore(t))
	// 上层 z=2、下层 z=1：覆盖方向与深度序相反，属「浅上深下」违规。
	regionID, upperID, lowerID := seedTwoStrataRegion(t, svc, 2, 1)
	if _, err := svc.CreateContact(regionID, upperID, lowerID, model.ContactCovers, "覆盖边"); err != nil {
		t.Fatalf("create contact: %v", err)
	}
	rep, err := svc.VerifyRegionOrder(regionID)
	if err != nil {
		t.Fatalf("verify order: %v", err)
	}
	if rep.ZOrderConsistent {
		t.Fatalf("expected z_order INCONSISTENT (upper deeper than lower), got consistent report %+v", rep)
	}
	if len(rep.ZOrderViolations) == 0 {
		t.Fatalf("expected at least 1 z_order violation, got %+v", rep.ZOrderViolations)
	}
}

// TestVerifyRegionOrderNormalChainConsistent 验证正常覆盖链路仍可通过：
// 上层 z 小、下层 z 大（浅上深下），验证应一致且无违规。
func TestVerifyRegionOrderNormalChainConsistent(t *testing.T) {
	svc := New(newTestStore(t))
	// 上层 z=0、下层 z=1：与覆盖方向一致。
	regionID, upperID, lowerID := seedTwoStrataRegion(t, svc, 0, 1)
	if _, err := svc.CreateContact(regionID, upperID, lowerID, model.ContactCovers, "覆盖边"); err != nil {
		t.Fatalf("create contact: %v", err)
	}
	rep, err := svc.VerifyRegionOrder(regionID)
	if err != nil {
		t.Fatalf("verify order: %v", err)
	}
	if rep.HasCycle || len(rep.SelfLoops) > 0 {
		t.Fatalf("unexpected cycle/self-loop: %+v", rep)
	}
	if !rep.ZOrderConsistent {
		t.Fatalf("expected z_order consistent for normal chain, got %+v", rep.ZOrderViolations)
	}
	if len(rep.ZOrderViolations) != 0 {
		t.Fatalf("expected no z_order violations, got %+v", rep.ZOrderViolations)
	}
}

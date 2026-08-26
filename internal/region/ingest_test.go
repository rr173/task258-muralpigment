package region

import (
	"testing"

	"task258-muralpigment/internal/model"
)

// TestValidateGeomValid 校验合法多边形（含闭合写法）应通过。
func TestValidateGeomValid(t *testing.T) {
	cases := []string{
		`[[0,0],[10,0],[10,8],[0,8]]`,                 // 矩形（冒烟测试用例）
		`[[0,0],[10,0],[10,8],[0,8],[0,0]]`,           // 矩形闭合写法
		`[[0,0],[5,9],[9,0]]`,                          // 三角形
		`[[0,0],[4,0],[4,4],[2,6],[0,4]]`,             // 凹五边形（无自交）
	}
	for _, g := range cases {
		if err := ValidateGeom(g); err != nil {
			t.Fatalf("valid geom %s rejected: %v", g, err)
		}
	}
}

// TestValidateGeomSelfIntersect 校验自交多边形应被拒绝。
func TestValidateGeomSelfIntersect(t *testing.T) {
	cases := []string{
		// 蝴蝶形：第二、四条边在中点相交。
		`[[0,0],[10,10],[0,10],[10,0]]`,
		// 沙漏：与上例同构，闭合写法。
		`[[0,0],[10,10],[0,10],[10,0],[0,0]]`,
		// 自交五边形：边 0-1 与边 3-4 相交。
		`[[0,0],[10,10],[2,2],[8,0],[0,8]]`,
	}
	for _, g := range cases {
		err := ValidateGeom(g)
		if err == nil {
			t.Fatalf("self-intersecting geom %s accepted", g)
		}
		if !model.Is(err, model.ErrBoundarySelfIntersect) {
			t.Fatalf("expected ErrBoundarySelfIntersect for %s, got %v", g, err)
		}
	}
}

// TestPrepareRegionRejectsSelfIntersect 校验 PrepareRegion 在自交时返回哨兵错误且不构造区域。
func TestPrepareRegionRejectsSelfIntersect(t *testing.T) {
	_, err := PrepareRegion("p1", "L", "0-50um", `[[0,0],[10,10],[0,10],[10,0]]`)
	if err == nil {
		t.Fatalf("expected self-intersect rejection")
	}
	if !model.Is(err, model.ErrBoundarySelfIntersect) {
		t.Fatalf("expected ErrBoundarySelfIntersect, got %v", err)
	}
}

// TestPrepareRegionAcceptsValid 校验合法多边形可构造区域。
func TestPrepareRegionAcceptsValid(t *testing.T) {
	r, err := PrepareRegion("p1", "L", "0-50um", `[[0,0],[10,0],[10,8],[0,8]]`)
	if err != nil {
		t.Fatalf("valid region rejected: %v", err)
	}
	if r.ID == "" || r.ContentHash == "" {
		t.Fatalf("region not prepared: %+v", r)
	}
}

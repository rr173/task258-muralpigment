// Package region 负责截面区域的导入与几何校验。
// 区域导入以内容哈希实现幂等；几何边界做自交检测，命中即拒绝（业务不变量之一）。
package region

import (
	"encoding/json"
	"errors"

	"task258-muralpigment/internal/model"
)

// point 是二维平面上的一个点。
type point struct {
	X, Y float64
}

// ParsePolygon 将 JSON 多边形（[[x,y],...]）解析为点序列。
// 支持闭合（首尾相同）与未闭合两种写法，统一返回去重闭合后的点环。
func ParsePolygon(geom string) ([]point, error) {
	if geom == "" {
		return nil, errors.New("empty geometry")
	}
	var raw [][]float64
	if err := json.Unmarshal([]byte(geom), &raw); err != nil {
		return nil, err
	}
	if len(raw) < 3 {
		return nil, errors.New("polygon needs at least 3 vertices")
	}
	pts := make([]point, 0, len(raw))
	for _, c := range raw {
		if len(c) != 2 {
			return nil, errors.New("each vertex needs exactly 2 coordinates")
		}
		pts = append(pts, point{X: c[0], Y: c[1]})
	}
	// 去掉闭合重复点，便于后续线段比较。
	if pts[0] == pts[len(pts)-1] {
		pts = pts[:len(pts)-1]
	}
	if len(pts) < 3 {
		return nil, errors.New("polygon needs at least 3 distinct vertices")
	}
	return pts, nil
}

// segmentsIntersect 判断线段 p1p2 与 p3p4 是否真正相交（不含仅端点相接）。
func segmentsIntersect(p1, p2, p3, p4 point) bool {
	// 方向（叉积）辅助。
	dir := func(a, b, c point) float64 {
		return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
	}
	d1 := dir(p3, p4, p1)
	d2 := dir(p3, p4, p2)
	d3 := dir(p1, p2, p3)
	d4 := dir(p1, p2, p4)
	// 严格跨立：异号即相交。
	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		return true
	}
	return false
}

// hasSelfIntersection 检查闭合点环是否存在非相邻边的相交。
// 相邻边（共享顶点）天然相接，不计为自交；仅检测真正跨立的非相邻边对。
func hasSelfIntersection(pts []point) bool {
	n := len(pts)
	if n < 4 {
		// 三角形不可能自交；少于三点已在解析阶段排除。
		return false
	}
	for i := 0; i < n; i++ {
		// j 从 i+2 起跳过与边 i 相邻的边；闭合环的首边与末边相邻，需额外跳过。
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			p1, p2 := pts[i], pts[(i+1)%n]
			p3, p4 := pts[j], pts[(j+1)%n]
			if segmentsIntersect(p1, p2, p3, p4) {
				return true
			}
		}
	}
	return false
}

// ValidateGeom 校验区域边界多边形不自交。解析失败返回 model.ErrInvalidInput，
// 自交返回 model.ErrBoundarySelfIntersect。
func ValidateGeom(geom string) error {
	pts, err := ParsePolygon(geom)
	if err != nil {
		return model.ErrInvalidInput
	}
	if hasSelfIntersection(pts) {
		return model.ErrBoundarySelfIntersect
	}
	return nil
}

// PrepareRegion 构造一个待导入区域，计算内容哈希并校验几何。
// 返回的 Region 已含幂等哈希；若 geom 自交则返回错误。
func PrepareRegion(projectID, label, depthGrid, geom string) (model.Region, error) {
	if err := ValidateGeom(geom); err != nil {
		return model.Region{}, err
	}
	hash := model.ContentHash(label, depthGrid, geom)
	now := model.NowMillis()
	r := model.Region{
		ID:          model.NewID("reg"),
		ProjectID:   projectID,
		Label:       label,
		DepthGrid:   depthGrid,
		Geom:        geom,
		ContentHash: hash,
		Status:      model.RegionPending,
		CreatedAt:   now,
	}
	return r, nil
}

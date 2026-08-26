// Package contact 负责层间接触关系的覆盖偏序验证与冲突检测。
// 覆盖偏序是本题核心算法：上层覆盖下层构成有向无环图，成环即矛盾。
package contact

import (
	"sort"

	"task258-muralpigment/internal/model"
)

// OrderReport 汇总一个区域内覆盖偏序的验证结论。
type OrderReport struct {
	RegionID          string   `json:"region_id"`
	Edges             int      `json:"edges"`
	CoversEdges       int      `json:"covers_edges"`
	IntrudesEdges     int      `json:"intrudes_edges"`
	HasCycle          bool     `json:"has_cycle"`
	CycleNodes        []string `json:"cycle_nodes"`
	SelfLoops         []string `json:"self_loops"`
	ZOrderConsistent  bool     `json:"z_order_consistent"`
	ZOrderViolations  []string `json:"z_order_violations"`
	Conflicts         []string `json:"conflicts"`
}

// directedKinds 参与偏序构建的关系类型。
var directedKinds = map[model.ContactKind]bool{
	model.ContactCovers:   true,
	model.ContactIntrudes: true,
}

// VerifyOrder 验证覆盖偏序：构建有向图并检测自环、成环与 z_order 一致性。
// 上层（upper）指向下层（lower）；自环与有环均视为矛盾。
func VerifyOrder(regionID string, relations []model.ContactRelation, strata []model.Stratum) OrderReport {
	rep := OrderReport{RegionID: regionID, ZOrderConsistent: true}

	zorder := make(map[string]int, len(strata))
	for _, s := range strata {
		zorder[s.ID] = s.ZOrder
	}

	adj := make(map[string][]string)
	// 用于成环检测的节点集合。
	nodes := make(map[string]bool)
	for _, c := range relations {
		if c.Kind == model.ContactConflicts {
			rep.Conflicts = append(rep.Conflicts, c.ID)
			continue
		}
		if !directedKinds[c.Kind] {
			continue
		}
		rep.Edges++
		if c.Kind == model.ContactCovers {
			rep.CoversEdges++
		} else {
			rep.IntrudesEdges++
		}
		// 自环检测。
		if c.UpperStratumID == c.LowerStratumID {
			rep.SelfLoops = append(rep.SelfLoops, c.ID)
			rep.HasCycle = true
			continue
		}
		adj[c.UpperStratumID] = append(adj[c.UpperStratumID], c.LowerStratumID)
		nodes[c.UpperStratumID] = true
		nodes[c.LowerStratumID] = true

		// z_order 一致性：z_order 小者在上、大者在下（浅上深下）。
		// 故上层 z_order 必须严格小于下层；上层 z_order >= 下层即矛盾。
		up, ok1 := zorder[c.UpperStratumID]
		lo, ok2 := zorder[c.LowerStratumID]
		if ok1 && ok2 && up >= lo {
			rep.ZOrderConsistent = false
			rep.ZOrderViolations = append(rep.ZOrderViolations,
				c.ID+": upper z="+itoa(up)+" >= lower z="+itoa(lo))
		}
	}

	if detectCycle(adj, nodes) {
		rep.HasCycle = true
		rep.CycleNodes = cycleNodes(adj, nodes)
	}
	sort.Strings(rep.SelfLoops)
	sort.Strings(rep.Conflicts)
	return rep
}

// detectCycle 用三色 DFS 判定有向图是否存在环。
func detectCycle(adj map[string][]string, nodes map[string]bool) bool {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(nodes))
	for n := range nodes {
		color[n] = white
	}
	var dfs func(u string) bool
	dfs = func(u string) bool {
		color[u] = gray
		for _, v := range adj[u] {
			if color[v] == gray {
				return true
			}
			if color[v] == white && dfs(v) {
				return true
			}
		}
		color[u] = black
		return false
	}
	for n := range nodes {
		if color[n] == white {
			if dfs(n) {
				return true
			}
		}
	}
	return false
}

// cycleNodes 收集处在环上的节点（近似：所有在进入环的 DFS 中变灰且未变黑者）。
func cycleNodes(adj map[string][]string, nodes map[string]bool) []string {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(nodes))
	for n := range nodes {
		color[n] = white
	}
	var inCycle []string
	var stack []string
	var dfs func(u string) bool
	dfs = func(u string) bool {
		color[u] = gray
		stack = append(stack, u)
		for _, v := range adj[u] {
			if color[v] == gray {
				// 找到回边，记录环上节点。
				idx := indexOf(stack, v)
				if idx >= 0 {
					inCycle = append(inCycle, stack[idx:]...)
				}
				return true
			}
			if color[v] == white && dfs(v) {
				return true
			}
		}
		stack = stack[:len(stack)-1]
		color[u] = black
		return false
	}
	for n := range nodes {
		if color[n] == white {
			_ = dfs(n)
		}
	}
	sort.Strings(inCycle)
	// 去重。
	seen := make(map[string]bool, len(inCycle))
	out := inCycle[:0]
	for _, n := range inCycle {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [12]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

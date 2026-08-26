package contact

import (
	"sort"

	"task258-muralpigment/internal/model"
)

// Conflict 描述一对接触关系之间的矛盾。
type Conflict struct {
	ContactID string   `json:"contact_id"`
	Reason    string   `json:"reason"`
	Pair      []string `json:"pair"`
}

// pairKey 生成无序层的稳定键，用于发现同一对层上的相反判定。
func pairKey(a, b string) string {
	if a <= b {
		return a + "|" + b
	}
	return b + "|" + a
}

// DetectConflicts 扫描接触关系集合，发现以下矛盾：
//  1. 任意关系判定为 conflicts；
//  2. 同一对层上同时存在 covers 与 intrudes（方向相反或相同方向的相反语义）；
//  3. 同一有序方向同时存在 covers 与 intrudes。
// 返回所有矛盾项（按 ContactID 排序）。
func DetectConflicts(relations []model.ContactRelation) []Conflict {
	var out []Conflict
	// 无序对 -> 出现的关系类型集合。
	byPair := make(map[string]map[model.ContactKind][]string)
	for _, c := range relations {
		if c.Kind == model.ContactConflicts {
			out = append(out, Conflict{
				ContactID: c.ID,
				Reason:    "关系被直接标记为冲突",
				Pair:      []string{c.UpperStratumID, c.LowerStratumID},
			})
			continue
		}
		key := pairKey(c.UpperStratumID, c.LowerStratumID)
		if byPair[key] == nil {
			byPair[key] = make(map[model.ContactKind][]string)
		}
		byPair[key][c.Kind] = append(byPair[key][c.Kind], c.ID)
	}
	for key, kinds := range byPair {
		hasCovers := len(kinds[model.ContactCovers]) > 0
		hasIntrudes := len(kinds[model.ContactIntrudes]) > 0
		if hasCovers && hasIntrudes {
			var ids []string
			ids = append(ids, kinds[model.ContactCovers]...)
			ids = append(ids, kinds[model.ContactIntrudes]...)
			sort.Strings(ids)
			parts := splitPair(key)
			out = append(out, Conflict{
				ContactID: ids[0],
				Reason:    "同一对层上同时存在覆盖与侵入判定",
				Pair:      parts,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ContactID < out[j].ContactID })
	return out
}

func splitPair(key string) []string {
	for i := 0; i < len(key); i++ {
		if key[i] == '|' {
			return []string{key[:i], key[i+1:]}
		}
	}
	return []string{key}
}

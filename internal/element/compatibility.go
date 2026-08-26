// Package element 负责颜料元素特征与层性质的相容性评分。
// 通过元素指纹集合判断一层更可能是原始绘制层、后期修补层还是样品污染层。
package element

import (
	"strings"

	"task258-muralpigment/internal/model"
)

// 元素指纹集合：传统矿物颜料、现代修补材料、生物污染标记。
// 注意：Ca（石灰/蛤粉）属传统白，归原始；现代白以 Ti/Ba/Zn 为代表。
var (
	originalMarkers = map[string]bool{
		"Hg": true, // 朱砂/辰砂（红）
		"Pb": true, // 铅丹（红橙）
		"Fe": true, // 赭石/赤铁矿（褐红）
		"Ca": true, // 石灰/蛤粉（白）
		"Cu": true, // 石绿/石青
		"As": true, // 雄黄
		"Sb": true, // 雌黄
		"C":  true, // 墨（碳黑）
		"Au": true, // 金箔
		"Mn": true, "Co": true, "Cr2O3": true,
	}
	repairMarkers = map[string]bool{
		"Ti":      true, // 钛白（现代）
		"Ba":      true, // 硫酸钡填充
		"Zn":      true, // 锌白（现代）
		"Cr":      true, // 现代铬黄/铬绿（与 Cr2O3 矿物区分，按标记语境）
		"Polymer": true, // 合成树脂（FTIR 检出，以特殊元素名记录）
		"Resin":   true, // 清漆/树脂
		"Al":      true, // 现代铝基填料
	}
	pollutionMarkers = map[string]bool{
		"Fungal": true, // 真菌标记
		"Spore":  true, // 孢子
		"N":      true, // 蛋白质/生物有机氮
		"P":      true, // 生物磷
		"Protein": true,
	}
)

// CompatScore 是一个候选性质及其相容性得分。
type CompatScore struct {
	Kind    model.StratumKind `json:"kind"`
	Score   float64           `json:"score"`
	Signals []string          `json:"signals"`
}

// CompatResult 汇总一层颜料的相容性评分结论。
type CompatResult struct {
	StratumID  string        `json:"stratum_id"`
	HasFeatures bool          `json:"has_features"`
	MissingUnit bool          `json:"missing_unit"`
	Scores     []CompatScore `json:"scores"`
	Best       model.StratumKind `json:"best"`
	BestScore  float64       `json:"best_score"`
}

// ScoreCompatibility 对给定元素特征做相容性评分。
// 规则：
//   - 任一特征缺少单位（Unit 为空）时 MissingUnit=true（业务上拒绝裁决）。
//   - 每个标记命中按权重累计得分（高含量权重更高）。
//   - Best 为得分最高的候选性质；若无特征则 Best=候选。
func ScoreCompatibility(stratumID string, features []model.ElementFeature) CompatResult {
	res := CompatResult{StratumID: stratumID, Scores: make([]CompatScore, 0, 3)}
	if len(features) == 0 {
		res.Best = model.KindCandidate
		return res
	}
	res.HasFeatures = true

	acc := map[model.StratumKind]*CompatScore{
		model.KindOriginal: {Kind: model.KindOriginal},
		model.KindRepair:   {Kind: model.KindRepair},
		model.KindPollution:{Kind: model.KindPollution},
	}

	for _, f := range features {
		if strings.TrimSpace(f.Unit) == "" {
			res.MissingUnit = true
		}
		el := strings.TrimSpace(f.Element)
		w := 1.0 + f.WeightPct/100.0 // 含量越高权重越大，但保持温和
		if originalMarkers[el] {
			acc[model.KindOriginal].Score += w
			acc[model.KindOriginal].Signals = append(acc[model.KindOriginal].Signals, el)
		}
		if repairMarkers[el] {
			acc[model.KindRepair].Score += w
			acc[model.KindRepair].Signals = append(acc[model.KindRepair].Signals, el)
		}
		if pollutionMarkers[el] {
			acc[model.KindPollution].Score += w
			acc[model.KindPollution].Signals = append(acc[model.KindPollution].Signals, el)
		}
	}

	for _, k := range []model.StratumKind{model.KindOriginal, model.KindRepair, model.KindPollution} {
		res.Scores = append(res.Scores, *acc[k])
		if acc[k].Score > res.BestScore {
			res.BestScore = acc[k].Score
			res.Best = k
		}
	}
	if res.BestScore == 0 {
		res.Best = model.KindCandidate
	}
	return res
}

// IsDominant 判断最佳性质是否显著优于次优（用于自动裁决置信度）。
func (r CompatResult) IsDominant() bool {
	if r.BestScore == 0 {
		return false
	}
	second := 0.0
	for _, s := range r.Scores {
		if s.Kind != r.Best && s.Score > second {
			second = s.Score
		}
	}
	return r.BestScore >= second*1.5 && r.BestScore >= 1.0
}

// Package adjudicate 综合元素相容性与接触关系，给出颜料层性质裁决建议。
package adjudicate

import (
	"task258-muralpigment/internal/element"
	"task258-muralpigment/internal/model"
)

// Decision 是一次裁决建议。
type Decision struct {
	Kind       model.StratumKind `json:"kind"`
	Reason     string            `json:"reason"`
	Confidence float64           `json:"confidence"`
}

// Decide 综合元素相容性与接触关系给出裁决。
//   - 特征缺失单位：拒绝裁决（Confidence=0，由编排层转 ErrFeatureUnitMissing）。
//   - 无特征：需补测，返回候选。
//   - 元素指纹显著主导：直接采纳最佳性质。
//   - 弱匹配但有接触关系佐证：采纳最佳性质但低置信。
//   - 其余：证据不足，建议人工复核（候选）。
func Decide(stratumID string, compat element.CompatResult, contacts []model.ContactRelation) Decision {
	if compat.MissingUnit {
		return Decision{Kind: model.KindCandidate, Reason: "元素特征缺失单位，拒绝裁决", Confidence: 0}
	}
	if !compat.HasFeatures {
		return Decision{Kind: model.KindCandidate, Reason: "尚无元素特征，需补测后再裁决", Confidence: 0}
	}
	if compat.IsDominant() {
		conf := compat.BestScore
		if conf > 1.0 {
			conf = 1.0
		}
		return Decision{Kind: compat.Best, Reason: "元素指纹显著匹配该层性质", Confidence: conf}
	}
	referenced := false
	for _, c := range contacts {
		if c.UpperStratumID == stratumID || c.LowerStratumID == stratumID {
			referenced = true
			_ = c.Kind
			break
		}
	}
	if referenced && compat.BestScore > 0 {
		return Decision{Kind: compat.Best, Reason: "弱元素匹配且有接触关系佐证", Confidence: 0.4}
	}
	return Decision{Kind: model.KindCandidate, Reason: "证据不足，建议人工复核", Confidence: 0}
}

package service

import (
	"task258-muralpigment/internal/adjudicate"
	"task258-muralpigment/internal/element"
	"task258-muralpigment/internal/model"
)

// Adjudication 是一次裁决的结果摘要。
type Adjudication struct {
	StratumID string               `json:"stratum_id"`
	VersionID string               `json:"version_id"`
	Decision  adjudicate.Decision  `json:"decision"`
	Applied   bool                 `json:"applied"`
}

// AdjudicateStratum 综合元素相容性与接触关系，对一层颜料做修补/污染裁决。
// 要求指定一个「草稿」态版本；版本已冻结/替代则拒绝（model.ErrVersionNotDraft），
// 冻结后不可再改写颜料层性质。特征缺失单位则拒绝（model.ErrFeatureUnitMissing）。
func (svc *Service) AdjudicateStratum(stratumID, versionID string) (Adjudication, error) {
	var out Adjudication
	out.StratumID = stratumID
	out.VersionID = versionID

	st, err := svc.store.GetStratum(stratumID)
	if err != nil {
		return out, err
	}
	ver, err := svc.store.GetVersion(versionID)
	if err != nil {
		return out, err
	}
	// 裁决只能落在草稿态版本上：冻结版本已锁定不可变结论，
	// 替代/共享版本同样不可再裁决。非草稿一律拒绝，冻结并不锁不住后续裁决。
	if ver.Status != model.VersionDraft {
		return out, model.ErrVersionNotDraft
	}

	features, err := svc.store.ListFeatures(stratumID)
	if err != nil {
		return out, err
	}
	compat := element.ScoreCompatibility(stratumID, features)

	strata, err := svc.store.ListStrata(st.RegionID)
	if err != nil {
		return out, err
	}
	// 仅取本层相关的接触关系用于佐证。
	contacts, err := svc.store.ListContacts(st.RegionID)
	if err != nil {
		return out, err
	}
	relevant := make([]model.ContactRelation, 0, len(contacts))
	for _, c := range contacts {
		if c.UpperStratumID == stratumID || c.LowerStratumID == stratumID {
			relevant = append(relevant, c)
		}
	}

	dec := adjudicate.Decide(stratumID, compat, relevant)
	out.Decision = dec
	_ = strata

	if dec.Confidence == 0 && compat.MissingUnit {
		return out, model.ErrFeatureUnitMissing
	}
	// 写入裁决结论（候选态也写回，供人工复核参考）。
	if err := svc.store.UpdateStratumKind(stratumID, dec.Kind, dec.Kind != model.KindCandidate); err != nil {
		return out, err
	}
	out.Applied = true
	return out, nil
}

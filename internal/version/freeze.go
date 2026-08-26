// Package version 负责解释版本的状态流转与不可变快照。
package version

import (
	"encoding/json"

	"task258-muralpigment/internal/model"
)

// CanFreeze 校验版本可否冻结：仅草稿或共享态可冻结。
func CanFreeze(v model.InterpretationVersion) error {
	if v.Status == model.VersionFrozen {
		return model.ErrFrozenVersion
	}
	if v.Status == model.VersionSuperseded {
		return model.ErrIllegalTransition
	}
	return nil
}

// CanSupersede 校验版本可否被替代：仅冻结态可被后续版本替代。
// 草稿/共享态尚未冻结为不可变快照，不应进入「已被替代」语义；
// 已被替代的版本亦不可重复替代。
func CanSupersede(v model.InterpretationVersion) error {
	if v.Status != model.VersionFrozen {
		return model.ErrIllegalTransition
	}
	return nil
}

// Snapshot 是冻结时写入的不可变解释结论。
type Snapshot struct {
	ProjectID string                  `json:"project_id"`
	VersionID string                  `json:"version_id"`
	Regions   []model.Region          `json:"regions"`
	Strata    []model.Stratum         `json:"strata"`
	Contacts  []model.ContactRelation `json:"contacts"`
	FrozenAt  int64                   `json:"frozen_at"`
}

// BuildSnapshot 将解释结论序列化为格式化 JSON 字符串，作为冻结快照。
func BuildSnapshot(v model.InterpretationVersion, regions []model.Region, strata []model.Stratum, contacts []model.ContactRelation) (string, error) {
	snap := Snapshot{
		ProjectID: v.ProjectID,
		VersionID: v.ID,
		Regions:   regions,
		Strata:    strata,
		Contacts:  contacts,
		FrozenAt:  v.FrozenAt,
	}
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

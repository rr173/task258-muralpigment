package service

import (
	"task258-muralpigment/internal/model"
	"task258-muralpigment/internal/version"
)

// CreateVersion 为项目创建一个草稿解释版本。
func (svc *Service) CreateVersion(projectID, label string) (model.InterpretationVersion, error) {
	if _, err := svc.store.GetProject(projectID); err != nil {
		return model.InterpretationVersion{}, err
	}
	v := model.InterpretationVersion{
		ID:        model.NewID("ver"),
		ProjectID: projectID,
		Label:     label,
		Status:    model.VersionDraft,
		Snapshot:  "",
		CreatedAt: model.NowMillis(),
		FrozenAt:  0,
	}
	if err := svc.store.CreateVersion(v); err != nil {
		return v, err
	}
	return v, nil
}

// GetVersion 返回版本。
func (svc *Service) GetVersion(id string) (model.InterpretationVersion, error) {
	return svc.store.GetVersion(id)
}

// ListVersions 返回项目下全部版本。
func (svc *Service) ListVersions(projectID string) ([]model.InterpretationVersion, error) {
	return svc.store.ListVersions(projectID)
}

// FreezeVersion 冻结版本：校验可冻结，构建不可变快照并写回。
func (svc *Service) FreezeVersion(versionID string) error {
	v, err := svc.store.GetVersion(versionID)
	if err != nil {
		return err
	}
	if err := version.CanFreeze(v); err != nil {
		return err
	}
	regions, err := svc.store.ListRegions(v.ProjectID)
	if err != nil {
		return err
	}
	var strata []model.Stratum
	var contacts []model.ContactRelation
	for _, r := range regions {
		ss, err := svc.store.ListStrata(r.ID)
		if err != nil {
			return err
		}
		strata = append(strata, ss...)
		cs, err := svc.store.ListContacts(r.ID)
		if err != nil {
			return err
		}
		contacts = append(contacts, cs...)
	}
	v.FrozenAt = model.NowMillis()
	snap, err := version.BuildSnapshot(v, regions, strata, contacts)
	if err != nil {
		return err
	}
	return svc.store.UpdateVersionStatus(versionID, model.VersionFrozen, snap, v.FrozenAt)
}

// SupersedeVersion 将已冻结版本标记为「替代」（被后续版本取代）。
func (svc *Service) SupersedeVersion(versionID string) error {
	v, err := svc.store.GetVersion(versionID)
	if err != nil {
		return err
	}
	if err := version.CanSupersede(v); err != nil {
		return err
	}
	if v.Status == model.VersionDraft {
		v.FrozenAt = model.NowMillis()
	}
	return svc.store.UpdateVersionStatus(versionID, model.VersionSuperseded, v.Snapshot, v.FrozenAt)
}

// ModifyFrozenRejected 是一个明确的拒绝路径：任何对已冻结版本的写操作都应返回该错误。
// 这里仅作为语义标注，实际拦截在各写方法的状态校验中。
func (svc *Service) ModifyFrozenRejected() error {
	return model.ErrFrozenVersion
}

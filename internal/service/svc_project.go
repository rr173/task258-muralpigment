package service

import (
	"task258-muralpigment/internal/model"
)

// CreateProject 创建一个新的截面研究项目，初始状态为「导入中」。
func (svc *Service) CreateProject(name, wallSite string) (model.SectionProject, error) {
	if name == "" {
		return model.SectionProject{}, model.ErrInvalidInput
	}
	now := model.NowMillis()
	p := model.SectionProject{
		ID:        model.NewID("prj"),
		Name:      name,
		WallSite:  wallSite,
		Status:    model.ProjectImporting,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := svc.store.CreateProject(p); err != nil {
		return p, err
	}
	return p, nil
}

// GetProject 返回项目。
func (svc *Service) GetProject(id string) (model.SectionProject, error) {
	return svc.store.GetProject(id)
}

// ListProjects 返回全部项目。
func (svc *Service) ListProjects() ([]model.SectionProject, error) {
	return svc.store.ListProjects()
}

// AdvanceProject 推进项目状态机，并按目标态做前置守卫检查。
//   importing -> layering：要求至少一个区域已进入「已分层」。
//   layering  -> reviewing：要求至少一个区域已进入「待复核」。
//   reviewing -> published：要求至少有一个冻结的解释版本。
//   published -> sealed：无额外守卫。
// 非法流转返回 model.ErrIllegalTransition。
func (svc *Service) AdvanceProject(id string) error {
	p, err := svc.store.GetProject(id)
	if err != nil {
		return err
	}
	switch p.Status {
	case model.ProjectImporting:
		regions, err := svc.store.ListRegions(id)
		if err != nil {
			return err
		}
		ok := false
		for _, r := range regions {
			if r.Status == model.RegionLayered || r.Status == model.RegionReviewed {
				ok = true
				break
			}
		}
		if !ok {
			return model.ErrIllegalTransition
		}
		return svc.store.UpdateProjectStatus(id, model.ProjectLayering, model.NowMillis())

	case model.ProjectLayering:
		regions, err := svc.store.ListRegions(id)
		if err != nil {
			return err
		}
		ok := false
		for _, r := range regions {
			if r.Status == model.RegionReviewed {
				ok = true
				break
			}
		}
		if !ok {
			return model.ErrIllegalTransition
		}
		return svc.store.UpdateProjectStatus(id, model.ProjectReviewing, model.NowMillis())

	case model.ProjectReviewing:
		versions, err := svc.store.ListVersions(id)
		if err != nil {
			return err
		}
		ok := false
		for _, v := range versions {
			if v.Status == model.VersionFrozen {
				ok = true
				break
			}
		}
		if !ok {
			return model.ErrIllegalTransition
		}
		return svc.store.UpdateProjectStatus(id, model.ProjectPublished, model.NowMillis())

	case model.ProjectPublished:
		return svc.store.UpdateProjectStatus(id, model.ProjectSealed, model.NowMillis())

	case model.ProjectSealed:
		return model.ErrIllegalTransition
	}
	return model.ErrIllegalTransition
}

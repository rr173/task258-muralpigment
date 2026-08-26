package service

import (
	"task258-muralpigment/internal/model"
	"task258-muralpigment/internal/region"
)

// ImportRegion 幂等导入一个截面区域。相同内容哈希不会重复建记录，
// 返回既有记录与 inserted=false。几何自交会在此拒绝。
func (svc *Service) ImportRegion(projectID, label, depthGrid, geom string) (model.Region, bool, error) {
	if _, err := svc.store.GetProject(projectID); err != nil {
		return model.Region{}, false, err
	}
	prepared, err := region.PrepareRegion(projectID, label, depthGrid, geom)
	if err != nil {
		return model.Region{}, false, err
	}
	return svc.store.ImportRegion(prepared)
}

// GetRegion 返回区域。
func (svc *Service) GetRegion(id string) (model.Region, error) {
	return svc.store.GetRegion(id)
}

// ListRegions 返回项目下全部区域。
func (svc *Service) ListRegions(projectID string) ([]model.Region, error) {
	return svc.store.ListRegions(projectID)
}

// MarkRegionLayered 将区域标记为「已分层」（录入层之后调用）。
func (svc *Service) MarkRegionLayered(regionID string) error {
	r, err := svc.store.GetRegion(regionID)
	if err != nil {
		return err
	}
	if r.Status != model.RegionPending {
		return model.ErrIllegalTransition
	}
	return svc.store.UpdateRegionStatus(regionID, model.RegionLayered)
}

// MarkRegionReviewed 将区域标记为「待复核」（接触关系验证之后调用）。
func (svc *Service) MarkRegionReviewed(regionID string) error {
	r, err := svc.store.GetRegion(regionID)
	if err != nil {
		return err
	}
	if r.Status != model.RegionLayered {
		return model.ErrIllegalTransition
	}
	return svc.store.UpdateRegionStatus(regionID, model.RegionReviewed)
}

package service

import (
	"task258-muralpigment/internal/model"
	"task258-muralpigment/internal/stratum"
)

// AddStratum 在区域内新增一层颜料。校验边界不变量，初始性质为候选，
// 并在首次成功录入后将区域推进到「已分层」。
func (svc *Service) AddStratum(regionID, label string, zOrder int, topDepth, bottomDepth float64, color, material, boundaryType string) (model.Stratum, error) {
	r, err := svc.store.GetRegion(regionID)
	if err != nil {
		return model.Stratum{}, err
	}
	s := model.Stratum{
		ID:           model.NewID("stt"),
		RegionID:     regionID,
		Label:        label,
		ZOrder:       zOrder,
		TopDepth:     topDepth,
		BottomDepth:  bottomDepth,
		Color:        color,
		Material:     material,
		BoundaryType: boundaryType,
		Kind:         model.KindCandidate,
		Adjudicated:  false,
		CreatedAt:    model.NowMillis(),
	}
	if err := stratum.Validate(s); err != nil {
		return model.Stratum{}, err
	}
	if err := svc.store.CreateStratum(s); err != nil {
		return s, err
	}
	// 首次录入层后，区域离开「待分层」。
	if r.Status == model.RegionPending {
		_ = svc.store.UpdateRegionStatus(regionID, model.RegionLayered)
	}
	return s, nil
}

// GetStratum 返回颜料层。
func (svc *Service) GetStratum(id string) (model.Stratum, error) {
	return svc.store.GetStratum(id)
}

// ListStrata 返回区域下全部颜料层。
func (svc *Service) ListStrata(regionID string) ([]model.Stratum, error) {
	return svc.store.ListStrata(regionID)
}

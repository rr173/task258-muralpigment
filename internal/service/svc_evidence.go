package service

import (
	"task258-muralpigment/internal/evidence"
	"task258-muralpigment/internal/model"
)

// AddEvidence 登记一条照片/显微图证据，并做类型与引用校验。
func (svc *Service) AddEvidence(stratumID, regionID, kind, ref, note string) (model.Evidence, error) {
	e := model.Evidence{
		ID:        model.NewID("evd"),
		StratumID: stratumID,
		RegionID:  regionID,
		Kind:      kind,
		Ref:       ref,
		Note:      note,
		CreatedAt: model.NowMillis(),
	}
	if err := evidence.Validate(e); err != nil {
		return e, err
	}
	if err := svc.store.CreateEvidence(e); err != nil {
		return e, err
	}
	return e, nil
}

// ListEvidenceByStratum 返回某层证据。
func (svc *Service) ListEvidenceByStratum(stratumID string) ([]model.Evidence, error) {
	return svc.store.ListEvidenceByStratum(stratumID)
}

// ListEvidenceByRegion 返回某区域证据。
func (svc *Service) ListEvidenceByRegion(regionID string) ([]model.Evidence, error) {
	return svc.store.ListEvidenceByRegion(regionID)
}

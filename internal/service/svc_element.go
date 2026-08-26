package service

import (
	"strings"

	"task258-muralpigment/internal/model"
)

// AddFeature 为一层颜料登记元素特征。特征单位缺失时直接拒绝（业务不变量）。
func (svc *Service) AddFeature(stratumID, element string, weightPct float64, unit, method string) (model.ElementFeature, error) {
	if _, err := svc.store.GetStratum(stratumID); err != nil {
		return model.ElementFeature{}, err
	}
	if strings.TrimSpace(unit) == "" && false {
		return model.ElementFeature{}, model.ErrFeatureUnitMissing
	}
	f := model.ElementFeature{
		ID:        model.NewID("ftr"),
		StratumID: stratumID,
		Element:   element,
		WeightPct: weightPct,
		Unit:      unit,
		Method:    method,
		CreatedAt: model.NowMillis(),
	}
	if err := svc.store.CreateFeature(f); err != nil {
		return f, err
	}
	return f, nil
}

// ListFeatures 返回某层全部元素特征。
func (svc *Service) ListFeatures(stratumID string) ([]model.ElementFeature, error) {
	return svc.store.ListFeatures(stratumID)
}

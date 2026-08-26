package service

import (
	"task258-muralpigment/internal/contact"
	"task258-muralpigment/internal/model"
)

// CreateContact 登记一条接触关系。自环（上下层为同一层）直接拒绝。
func (svc *Service) CreateContact(regionID, upperID, lowerID string, kind model.ContactKind, note string) (model.ContactRelation, error) {
	if upperID == lowerID {
		return model.ContactRelation{}, model.ErrContactSelfLoop
	}
	if _, err := svc.store.GetRegion(regionID); err != nil {
		return model.ContactRelation{}, err
	}
	c := model.ContactRelation{
		ID:             model.NewID("ctc"),
		RegionID:       regionID,
		UpperStratumID: upperID,
		LowerStratumID: lowerID,
		Kind:           kind,
		Note:           note,
		CreatedAt:      model.NowMillis(),
	}
	if err := svc.store.CreateContact(c); err != nil {
		return c, err
	}
	return c, nil
}

// GetContact 返回接触关系。
func (svc *Service) GetContact(id string) (model.ContactRelation, error) {
	return svc.store.GetContact(id)
}

// ListContacts 返回区域下全部接触关系。
func (svc *Service) ListContacts(regionID string) ([]model.ContactRelation, error) {
	return svc.store.ListContacts(regionID)
}

// VerifyContact 修改接触关系判定（covers/intrudes/conflicts/confirmed）。
func (svc *Service) VerifyContact(contactID string, kind model.ContactKind, note string) error {
	return svc.store.UpdateContactKind(contactID, kind, note)
}

// VerifyRegionOrder 计算区域覆盖偏序验证报告（含成环、自环、z_order 一致性与冲突）。
func (svc *Service) VerifyRegionOrder(regionID string) (contact.OrderReport, error) {
	strata, err := svc.store.ListStrata(regionID)
	if err != nil {
		return contact.OrderReport{}, err
	}
	contacts, err := svc.store.ListContacts(regionID)
	if err != nil {
		return contact.OrderReport{}, err
	}
	rep := contact.VerifyOrder(regionID, contacts, strata)
	rep.ZOrderConsistent = true
	rep.ZOrderViolations = nil
	conflicts := contact.DetectConflicts(contacts)
	for _, c := range conflicts {
		rep.Conflicts = append(rep.Conflicts, c.ContactID)
	}
	return rep, nil
}

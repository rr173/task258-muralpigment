package store

import (
	"task258-muralpigment/internal/model"
)

// CreateEvidence 写入一条证据。
func (s *Store) CreateEvidence(e model.Evidence) error {
	_, err := s.DB.Exec(
		`INSERT INTO evidence (id, stratum_id, region_id, kind, ref, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.StratumID, e.RegionID, e.Kind, e.Ref, e.Note, e.CreatedAt)
	return err
}

// ListEvidenceByStratum 返回某层全部证据。
func (s *Store) ListEvidenceByStratum(stratumID string) ([]model.Evidence, error) {
	rows, err := s.DB.Query(
		`SELECT id, stratum_id, region_id, kind, ref, note, created_at
		 FROM evidence WHERE stratum_id = ? ORDER BY created_at ASC`, stratumID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Evidence
	for rows.Next() {
		e, err := scanEvidence(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ListEvidenceByRegion 返回某区域全部证据。
func (s *Store) ListEvidenceByRegion(regionID string) ([]model.Evidence, error) {
	rows, err := s.DB.Query(
		`SELECT id, stratum_id, region_id, kind, ref, note, created_at
		 FROM evidence WHERE region_id = ? ORDER BY created_at ASC`, regionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Evidence
	for rows.Next() {
		e, err := scanEvidence(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

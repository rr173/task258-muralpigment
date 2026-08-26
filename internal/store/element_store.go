package store

import (
	"task258-muralpigment/internal/model"
)

// CreateFeature 写入一条元素特征。
func (s *Store) CreateFeature(f model.ElementFeature) error {
	_, err := s.DB.Exec(
		`INSERT INTO features (id, stratum_id, element, weight_pct, unit, method, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		f.ID, f.StratumID, f.Element, f.WeightPct, f.Unit, f.Method, f.CreatedAt)
	return err
}

// ListFeatures 返回某层全部元素特征。
func (s *Store) ListFeatures(stratumID string) ([]model.ElementFeature, error) {
	rows, err := s.DB.Query(
		`SELECT id, stratum_id, element, weight_pct, unit, method, created_at
		 FROM features WHERE stratum_id = ? ORDER BY element ASC, created_at ASC`, stratumID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ElementFeature
	for rows.Next() {
		f, err := scanFeature(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

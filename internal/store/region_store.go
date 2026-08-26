package store

import (
	"database/sql"

	"task258-muralpigment/internal/model"
)

// ImportRegion 幂等导入区域：若 content_hash 已存在则忽略插入并返回既有记录。
func (s *Store) ImportRegion(r model.Region) (model.Region, bool, error) {
	res, err := s.DB.Exec(
		`INSERT OR IGNORE INTO regions
		 (id, project_id, label, depth_grid, geom, content_hash, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.ProjectID, r.Label, r.DepthGrid, r.Geom, r.ContentHash, string(r.Status), r.CreatedAt)
	if err != nil {
		return r, false, err
	}
	inserted, _ := res.RowsAffected()
	existing, err := s.GetRegionByHash(r.ContentHash)
	if err != nil {
		return r, false, err
	}
	return existing, inserted > 0, nil
}

// GetRegionByHash 按内容哈希读取区域（幂等去重用）。
func (s *Store) GetRegionByHash(hash string) (model.Region, error) {
	row := s.DB.QueryRow(
		`SELECT id, project_id, label, depth_grid, geom, content_hash, status, created_at
		 FROM regions WHERE content_hash = ?`, hash)
	r, err := scanRegion(row.Scan)
	if err == sql.ErrNoRows {
		return r, model.ErrNotFound
	}
	return r, err
}

// GetRegion 按 ID 读取区域。
func (s *Store) GetRegion(id string) (model.Region, error) {
	row := s.DB.QueryRow(
		`SELECT id, project_id, label, depth_grid, geom, content_hash, status, created_at
		 FROM regions WHERE id = ?`, id)
	r, err := scanRegion(row.Scan)
	if err == sql.ErrNoRows {
		return r, model.ErrNotFound
	}
	return r, err
}

// ListRegions 返回项目下全部区域。
func (s *Store) ListRegions(projectID string) ([]model.Region, error) {
	rows, err := s.DB.Query(
		`SELECT id, project_id, label, depth_grid, geom, content_hash, status, created_at
		 FROM regions WHERE project_id = ? ORDER BY created_at ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Region
	for rows.Next() {
		r, err := scanRegion(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateRegionStatus 修改区域状态。
func (s *Store) UpdateRegionStatus(id string, status model.RegionStatus) error {
	res, err := s.DB.Exec(`UPDATE regions SET status = ? WHERE id = ?`, string(status), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

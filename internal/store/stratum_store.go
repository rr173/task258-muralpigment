package store

import (
	"database/sql"

	"task258-muralpigment/internal/model"
)

// CreateStratum 写入一层颜料。
func (s *Store) CreateStratum(st model.Stratum) error {
	_, err := s.DB.Exec(
		`INSERT INTO strata
		 (id, region_id, label, z_order, top_depth, bottom_depth, color, material, boundary_type, kind, adjudicated, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		st.ID, st.RegionID, st.Label, st.ZOrder, st.TopDepth, st.BottomDepth,
		st.Color, st.Material, st.BoundaryType, string(st.Kind), boolToInt(st.Adjudicated), st.CreatedAt)
	return err
}

// GetStratum 按 ID 读取颜料层。
func (s *Store) GetStratum(id string) (model.Stratum, error) {
	row := s.DB.QueryRow(
		`SELECT id, region_id, label, z_order, top_depth, bottom_depth, color, material,
		 boundary_type, kind, adjudicated, created_at FROM strata WHERE id = ?`, id)
	st, err := scanStratum(row.Scan)
	if err == sql.ErrNoRows {
		return st, model.ErrNotFound
	}
	return st, err
}

// ListStrata 返回区域下全部颜料层，按 z_order 升序。
func (s *Store) ListStrata(regionID string) ([]model.Stratum, error) {
	rows, err := s.DB.Query(
		`SELECT id, region_id, label, z_order, top_depth, bottom_depth, color, material,
		 boundary_type, kind, adjudicated, created_at FROM strata
		 WHERE region_id = ? ORDER BY z_order ASC, created_at ASC`, regionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Stratum
	for rows.Next() {
		st, err := scanStratum(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// UpdateStratumKind 写回裁决结果（kind + adjudicated 标记）。
func (s *Store) UpdateStratumKind(id string, kind model.StratumKind, adjudicated bool) error {
	res, err := s.DB.Exec(
		`UPDATE strata SET kind = ?, adjudicated = ? WHERE id = ?`,
		string(kind), boolToInt(adjudicated), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// boolToInt 将 bool 转 SQL 整型。
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

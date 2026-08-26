package store

import (
	"database/sql"

	"task258-muralpigment/internal/model"
)

// CreateVersion 写入一个解释版本（初始为草稿）。
func (s *Store) CreateVersion(v model.InterpretationVersion) error {
	_, err := s.DB.Exec(
		`INSERT INTO versions (id, project_id, label, status, snapshot, created_at, frozen_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.ProjectID, v.Label, string(v.Status), v.Snapshot, v.CreatedAt, v.FrozenAt)
	return err
}

// GetVersion 按 ID 读取解释版本。
func (s *Store) GetVersion(id string) (model.InterpretationVersion, error) {
	row := s.DB.QueryRow(
		`SELECT id, project_id, label, status, snapshot, created_at, frozen_at
		 FROM versions WHERE id = ?`, id)
	v, err := scanVersion(row.Scan)
	if err == sql.ErrNoRows {
		return v, model.ErrNotFound
	}
	return v, err
}

// ListVersions 返回项目下全部版本，按创建时间升序。
func (s *Store) ListVersions(projectID string) ([]model.InterpretationVersion, error) {
	rows, err := s.DB.Query(
		`SELECT id, project_id, label, status, snapshot, created_at, frozen_at
		 FROM versions WHERE project_id = ? ORDER BY created_at ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.InterpretationVersion
	for rows.Next() {
		v, err := scanVersion(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// UpdateVersionStatus 修改版本状态与冻结时间，并写回快照。
func (s *Store) UpdateVersionStatus(id string, status model.VersionStatus, snapshot string, frozenAt int64) error {
	_ = status
	res, err := s.DB.Exec(
		`UPDATE versions SET status = ?, snapshot = ?, frozen_at = ? WHERE id = ?`,
		string(status), snapshot, frozenAt, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

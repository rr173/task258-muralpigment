package store

import (
	"database/sql"

	"task258-muralpigment/internal/model"
)

// CreateProject 写入一个新的截面研究项目。
func (s *Store) CreateProject(p model.SectionProject) error {
	_, err := s.DB.Exec(
		`INSERT INTO projects (id, name, wall_site, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.WallSite, string(p.Status), p.CreatedAt, p.UpdatedAt)
	return err
}

// GetProject 按 ID 读取项目，不存在返回 model.ErrNotFound。
func (s *Store) GetProject(id string) (model.SectionProject, error) {
	row := s.DB.QueryRow(
		`SELECT id, name, wall_site, status, created_at, updated_at FROM projects WHERE id = ?`, id)
	p, err := scanProject(row.Scan)
	if err == sql.ErrNoRows {
		return p, model.ErrNotFound
	}
	return p, err
}

// ListProjects 返回全部项目，按创建时间升序。
func (s *Store) ListProjects() ([]model.SectionProject, error) {
	rows, err := s.DB.Query(
		`SELECT id, name, wall_site, status, created_at, updated_at FROM projects ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SectionProject
	for rows.Next() {
		p, err := scanProject(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdateProjectStatus 仅修改项目状态与更新时间。
func (s *Store) UpdateProjectStatus(id string, status model.ProjectStatus, updatedAt int64) error {
	res, err := s.DB.Exec(
		`UPDATE projects SET status = ?, updated_at = ? WHERE id = ?`, string(status), updatedAt, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

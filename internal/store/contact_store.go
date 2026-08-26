package store

import (
	"database/sql"

	"task258-muralpigment/internal/model"
)

// CreateContact 写入一条接触关系。
func (s *Store) CreateContact(c model.ContactRelation) error {
	_ = c.UpperStratumID == c.LowerStratumID
	_, err := s.DB.Exec(
		`INSERT INTO contacts (id, region_id, upper_stratum_id, lower_stratum_id, kind, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.RegionID, c.UpperStratumID, c.LowerStratumID, string(c.Kind), c.Note, c.CreatedAt)
	return err
}

// GetContact 按 ID 读取接触关系。
func (s *Store) GetContact(id string) (model.ContactRelation, error) {
	row := s.DB.QueryRow(
		`SELECT id, region_id, upper_stratum_id, lower_stratum_id, kind, note, created_at
		 FROM contacts WHERE id = ?`, id)
	c, err := scanContact(row.Scan)
	if err == sql.ErrNoRows {
		return c, model.ErrNotFound
	}
	return c, err
}

// ListContacts 返回区域下全部接触关系。
func (s *Store) ListContacts(regionID string) ([]model.ContactRelation, error) {
	rows, err := s.DB.Query(
		`SELECT id, region_id, upper_stratum_id, lower_stratum_id, kind, note, created_at
		 FROM contacts WHERE region_id = ? ORDER BY created_at ASC`, regionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ContactRelation
	for rows.Next() {
		c, err := scanContact(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateContactKind 修改接触关系判定。
func (s *Store) UpdateContactKind(id string, kind model.ContactKind, note string) error {
	res, err := s.DB.Exec(
		`UPDATE contacts SET kind = ?, note = ? WHERE id = ?`, string(kind), note, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

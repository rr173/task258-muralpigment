// Package store 负责所有实体的 SQLite 持久化：建表迁移、幂等导入与 CRUD。
// 使用 modernc.org/sqlite 纯 Go 驱动，CGO 无关，离线可构建。
package store

import (
	"database/sql"

	_ "modernc.org/sqlite"

	"task258-muralpigment/internal/model"
)

// Store 包裹一个 SQLite 连接，所有实体读写方法挂在 *Store 上。
type Store struct {
	DB *sql.DB
}

// Open 打开（必要时创建）SQLite 数据库并执行业务表迁移。
// 连接启用外键与 WAL，保证并发写入安全与崩溃可恢复。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// 基础调优：开启 WAL 与外键约束，提升并发与一致性。
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA synchronous=NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	if err := Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{DB: db}, nil
}

// Close 关闭底层数据库连接。
func (s *Store) Close() error {
	return s.DB.Close()
}

// Migrate 创建全部业务表（幂等）。
func Migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			wall_site TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS regions (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			label TEXT NOT NULL,
			depth_grid TEXT NOT NULL DEFAULT '',
			geom TEXT NOT NULL DEFAULT '',
			content_hash TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			FOREIGN KEY (project_id) REFERENCES projects(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_regions_project ON regions(project_id);`,
		`CREATE TABLE IF NOT EXISTS strata (
			id TEXT PRIMARY KEY,
			region_id TEXT NOT NULL,
			label TEXT NOT NULL,
			z_order INTEGER NOT NULL DEFAULT 0,
			top_depth REAL NOT NULL DEFAULT 0,
			bottom_depth REAL NOT NULL DEFAULT 0,
			color TEXT NOT NULL DEFAULT '',
			material TEXT NOT NULL DEFAULT '',
			boundary_type TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL,
			adjudicated INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			FOREIGN KEY (region_id) REFERENCES regions(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_strata_region ON strata(region_id);`,
		`CREATE TABLE IF NOT EXISTS features (
			id TEXT PRIMARY KEY,
			stratum_id TEXT NOT NULL,
			element TEXT NOT NULL,
			weight_pct REAL NOT NULL DEFAULT 0,
			unit TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL,
			FOREIGN KEY (stratum_id) REFERENCES strata(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_features_stratum ON features(stratum_id);`,
		`CREATE TABLE IF NOT EXISTS contacts (
			id TEXT PRIMARY KEY,
			region_id TEXT NOT NULL,
			upper_stratum_id TEXT NOT NULL,
			lower_stratum_id TEXT NOT NULL,
			kind TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL,
			FOREIGN KEY (region_id) REFERENCES regions(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_contacts_region ON contacts(region_id);`,
		`CREATE TABLE IF NOT EXISTS versions (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			label TEXT NOT NULL,
			status TEXT NOT NULL,
			snapshot TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL,
			frozen_at INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY (project_id) REFERENCES projects(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_versions_project ON versions(project_id);`,
		`CREATE TABLE IF NOT EXISTS evidence (
			id TEXT PRIMARY KEY,
			stratum_id TEXT NOT NULL DEFAULT '',
			region_id TEXT NOT NULL DEFAULT '',
			kind TEXT NOT NULL DEFAULT '',
			ref TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_evidence_stratum ON evidence(stratum_id);`,
		`CREATE INDEX IF NOT EXISTS idx_evidence_region ON evidence(region_id);`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// tx 在事务中执行 fn，提交或回滚由错误决定。
func (s *Store) tx(fn func(*sql.Tx) error) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// scanProject 从行中读取项目字段。
func scanProject(scan func(dest ...any) error) (model.SectionProject, error) {
	var p model.SectionProject
	var ws, st string
	if err := scan(&p.ID, &p.Name, &ws, &st, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return p, err
	}
	p.WallSite = ws
	p.Status = model.ProjectStatus(st)
	return p, nil
}

// scanRegion 从行中读取区域字段。
func scanRegion(scan func(dest ...any) error) (model.Region, error) {
	var r model.Region
	var dg, geom, hash, st string
	if err := scan(&r.ID, &r.ProjectID, &r.Label, &dg, &geom, &hash, &st, &r.CreatedAt); err != nil {
		return r, err
	}
	r.DepthGrid = dg
	r.Geom = geom
	r.ContentHash = hash
	r.Status = model.RegionStatus(st)
	return r, nil
}

// scanStratum 从行中读取颜料层字段。
func scanStratum(scan func(dest ...any) error) (model.Stratum, error) {
	var s model.Stratum
	var kind string
	var adj int
	if err := scan(&s.ID, &s.RegionID, &s.Label, &s.ZOrder, &s.TopDepth, &s.BottomDepth,
		&s.Color, &s.Material, &s.BoundaryType, &kind, &adj, &s.CreatedAt); err != nil {
		return s, err
	}
	s.Kind = model.StratumKind(kind)
	s.Adjudicated = adj != 0
	return s, nil
}

// scanFeature 从行中读取元素特征字段。
func scanFeature(scan func(dest ...any) error) (model.ElementFeature, error) {
	var f model.ElementFeature
	if err := scan(&f.ID, &f.StratumID, &f.Element, &f.WeightPct, &f.Unit, &f.Method, &f.CreatedAt); err != nil {
		return f, err
	}
	return f, nil
}

// scanContact 从行中读取接触关系字段。
func scanContact(scan func(dest ...any) error) (model.ContactRelation, error) {
	var c model.ContactRelation
	var kind string
	if err := scan(&c.ID, &c.RegionID, &c.UpperStratumID, &c.LowerStratumID, &kind, &c.Note, &c.CreatedAt); err != nil {
		return c, err
	}
	c.Kind = model.ContactKind(kind)
	return c, nil
}

// scanVersion 从行中读取解释版本字段。
func scanVersion(scan func(dest ...any) error) (model.InterpretationVersion, error) {
	var v model.InterpretationVersion
	var st string
	if err := scan(&v.ID, &v.ProjectID, &v.Label, &st, &v.Snapshot, &v.CreatedAt, &v.FrozenAt); err != nil {
		return v, err
	}
	v.Status = model.VersionStatus(st)
	return v, nil
}

// scanEvidence 从行中读取证据字段。
func scanEvidence(scan func(dest ...any) error) (model.Evidence, error) {
	var e model.Evidence
	if err := scan(&e.ID, &e.StratumID, &e.RegionID, &e.Kind, &e.Ref, &e.Note, &e.CreatedAt); err != nil {
		return e, err
	}
	return e, nil
}

// Package model 定义古壁画颜料层覆盖关系复核台的核心领域实体与枚举。
//
// 领域背景：文物科学研究者需要判断壁画显微截面中一层颜色变化，究竟是原始绘制层、
// 后期修补层，还是样品污染层。为此要导入截面区域与层边界、登记颜料元素特征、
// 验证层间覆盖偏序、裁决修补/污染，并发布不可变的解释版本。
//
// 本文件只承载数据结构与枚举常量，不包含持久化或业务逻辑。
package model

import "time"

// ProjectStatus 描述截面研究项目的生命周期阶段。
type ProjectStatus string

const (
	// ProjectImporting 导入中：项目已建立，截面区域与层仍在录入。
	ProjectImporting ProjectStatus = "importing"
	// ProjectLayering 待分层：区域与层已录入，等待建立接触关系。
	ProjectLayering ProjectStatus = "layering"
	// ProjectReviewing 待复核：接触关系已验证，等待裁决与版本发布。
	ProjectReviewing ProjectStatus = "reviewing"
	// ProjectPublished 已发布：已冻结至少一个解释版本。
	ProjectPublished ProjectStatus = "published"
	// ProjectSealed 封存：研究结论定稿，仅作归档只读。
	ProjectSealed ProjectStatus = "sealed"
)

// RegionStatus 描述单个截面区域的录入进度。
type RegionStatus string

const (
	// RegionPending 待分层：区域已导入但尚未录入层。
	RegionPending RegionStatus = "pending"
	// RegionLayered 已分层：层与边界已录入。
	RegionLayered RegionStatus = "layered"
	// RegionReviewed 待复核：接触关系已验证。
	RegionReviewed RegionStatus = "reviewed"
)

// StratumKind 描述一层颜料被裁决后的性质。
type StratumKind string

const (
	// KindCandidate 候选：尚未裁决。
	KindCandidate StratumKind = "candidate"
	// KindOriginal 原始：原始绘制层。
	KindOriginal StratumKind = "original"
	// KindRepair 修补：后期修补层（如清漆、树脂填色）。
	KindRepair StratumKind = "repair"
	// KindPollution 污染：样品污染（如霉菌、沉积物）。
	KindPollution StratumKind = "pollution"
	// KindExcluded 排除：误合并或无关区域，从复核中排除。
	KindExcluded StratumKind = "excluded"
)

// ContactKind 描述两个颜料层之间的接触关系判定。
type ContactKind string

const (
	// ContactPending 待验证：接触边已登记，尚未判定。
	ContactPending ContactKind = "pending"
	// ContactCovers 覆盖：上层明确覆盖下层。
	ContactCovers ContactKind = "covers"
	// ContactIntrudes 侵入：上层以舌状侵入下层。
	ContactIntrudes ContactKind = "intrudes"
	// ContactConflicts 冲突：观测与偏序假设矛盾。
	ContactConflicts ContactKind = "conflicts"
	// ContactConfirmed 确认：经复核确认的最终关系。
	ContactConfirmed ContactKind = "confirmed"
)

// VersionStatus 描述解释版本的生命周期。
type VersionStatus string

const (
	// VersionDraft 草稿：可继续编辑的版本。
	VersionDraft VersionStatus = "draft"
	// VersionShared 共享：已对外共享但尚可冻结。
	VersionShared VersionStatus = "shared"
	// VersionFrozen 冻结：不可变快照，锁定全部裁决。
	VersionFrozen VersionStatus = "frozen"
	// VersionSuperseded 替代：被后续版本取代。
	VersionSuperseded VersionStatus = "superseded"
)

// SectionProject 是一次壁面截面研究的总容器。
type SectionProject struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	WallSite  string       `json:"wall_site"`
	Status    ProjectStatus `json:"status"`
	CreatedAt int64        `json:"created_at"`
	UpdatedAt int64        `json:"updated_at"`
}

// Region 是截面中的一个待复核区域，导入内容以哈希幂等。
type Region struct {
	ID          string      `json:"id"`
	ProjectID   string      `json:"project_id"`
	Label       string      `json:"label"`
	DepthGrid   string      `json:"depth_grid"`
	Geom        string      `json:"geom"`
	ContentHash string      `json:"content_hash"`
	Status      RegionStatus `json:"status"`
	CreatedAt   int64       `json:"created_at"`
}

// Stratum 是区域中的一层颜料，含深度与边界信息。
type Stratum struct {
	ID           string     `json:"id"`
	RegionID     string     `json:"region_id"`
	Label        string     `json:"label"`
	ZOrder       int        `json:"z_order"`
	TopDepth     float64    `json:"top_depth"`
	BottomDepth  float64    `json:"bottom_depth"`
	Color        string     `json:"color"`
	Material     string     `json:"material"`
	BoundaryType string     `json:"boundary_type"`
	Kind         StratumKind `json:"kind"`
	Adjudicated  bool       `json:"adjudicated"`
	CreatedAt    int64      `json:"created_at"`
}

// ElementFeature 是对某层颜料做的元素成分分析特征。
type ElementFeature struct {
	ID        string  `json:"id"`
	StratumID string  `json:"stratum_id"`
	Element   string  `json:"element"`
	WeightPct float64 `json:"weight_pct"`
	Unit      string  `json:"unit"`
	Method    string  `json:"method"`
	CreatedAt int64   `json:"created_at"`
}

// ContactRelation 描述区域内两层之间的接触边与判定。
type ContactRelation struct {
	ID             string      `json:"id"`
	RegionID       string      `json:"region_id"`
	UpperStratumID string      `json:"upper_stratum_id"`
	LowerStratumID string      `json:"lower_stratum_id"`
	Kind           ContactKind `json:"kind"`
	Note           string      `json:"note"`
	CreatedAt      int64       `json:"created_at"`
}

// InterpretationVersion 是不可变的解释结论快照。
type InterpretationVersion struct {
	ID        string       `json:"id"`
	ProjectID string       `json:"project_id"`
	Label     string       `json:"label"`
	Status    VersionStatus `json:"status"`
	Snapshot  string       `json:"snapshot"`
	CreatedAt int64        `json:"created_at"`
	FrozenAt  int64        `json:"frozen_at"`
}

// Evidence 是支撑裁决的照片或显微图证据。
type Evidence struct {
	ID        string `json:"id"`
	StratumID string `json:"stratum_id"`
	RegionID  string `json:"region_id"`
	Kind      string `json:"kind"`
	Ref       string `json:"ref"`
	Note      string `json:"note"`
	CreatedAt int64  `json:"created_at"`
}

// NowMillis 返回当前 Unix 毫秒时间戳（用于 CreatedAt/UpdatedAt）。
func NowMillis() int64 {
	return time.Now().UnixMilli()
}

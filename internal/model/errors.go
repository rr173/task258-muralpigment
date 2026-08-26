package model

import "errors"

// 领域错误：业务包与编排层统一返回这些哨兵错误，HTTP 层据此映射状态码。
var (
	// ErrNotFound 表示请求的资源不存在。
	ErrNotFound = errors.New("resource not found")
	// ErrDuplicate 表示唯一键冲突（如区域内容哈希重复导入）。
	ErrDuplicate = errors.New("duplicate resource")
	// ErrInvalidInput 表示入参不合法（字段缺失或格式错误）。
	ErrInvalidInput = errors.New("invalid input")
	// ErrBoundarySelfIntersect 表示层边界多边形自交，业务上拒绝。
	ErrBoundarySelfIntersect = errors.New("boundary polygon self-intersects")
	// ErrFeatureUnitMissing 表示元素特征缺少单位，无法比较。
	ErrFeatureUnitMissing = errors.New("element feature unit missing")
	// ErrContactSelfLoop 表示接触关系两端指向同一层（自环）。
	ErrContactSelfLoop = errors.New("contact relation self-loop")
	// ErrConflictDetected 表示检测到接触关系冲突或覆盖偏序成环。
	ErrConflictDetected = errors.New("contact conflict or coverage cycle detected")
	// ErrFrozenVersion 表示试图修改已冻结的不可变版本。
	ErrFrozenVersion = errors.New("cannot modify frozen version")
	// ErrIllegalTransition 表示状态机流转不合法。
	ErrIllegalTransition = errors.New("illegal state transition")
	// ErrVersionNotDraft 表示操作要求版本处于草稿态。
	ErrVersionNotDraft = errors.New("version is not in draft state")
)

// Is 是 errors.Is 的便捷封装，供业务包判定哨兵错误。
func Is(err, target error) bool {
	return errors.Is(err, target)
}

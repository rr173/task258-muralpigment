// Package stratum 负责颜料层边界与深度序的校验。
package stratum

import (
	"task258-muralpigment/internal/model"
)

// validBoundaryTypes 列举允许的边界类型。
var validBoundaryTypes = map[string]bool{
	"清漆":  true,
	"硬边":  true,
	"渐变":  true,
	"clearcoat": true,
	"sharp":     true,
	"gradient":  true,
}

// Validate 校验一层颜料的核心不变量：
//   - 深度区间合法（top <= bottom，且非负数）
//   - 边界类型在允许集合内
//   - z_order 非负
// 不合法返回 model.ErrInvalidInput。
func Validate(s model.Stratum) error {
	if s.ZOrder < 0 {
		return model.ErrInvalidInput
	}
	if s.TopDepth < 0 || s.BottomDepth < 0 {
		return model.ErrInvalidInput
	}
	if s.TopDepth > s.BottomDepth {
		return model.ErrInvalidInput
	}
	if s.BoundaryType != "" && !validBoundaryTypes[s.BoundaryType] {
		return model.ErrInvalidInput
	}
	return nil
}

// DepthMid 返回该层在深度网格上的中值深度，用于偏序推断与展示。
func DepthMid(s model.Stratum) float64 {
	return (s.TopDepth + s.BottomDepth) / 2.0
}

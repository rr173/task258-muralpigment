// Package evidence 负责照片/显微图证据的登记校验。
package evidence

import (
	"task258-muralpigment/internal/model"
)

// validKinds 列举允许的证据类型。
var validKinds = map[string]bool{
	"photo":     true,
	"micrograph": true,
	"照片":       true,
	"显微图":     true,
}

// Validate 校验证据登记的合法性：
//   - 类型必须在允许集合内；
//   - 引用（ref）不可为空；
//   - 必须关联到某层或某区域。
// 不合法返回 model.ErrInvalidInput。
func Validate(e model.Evidence) error {
	if !validKinds[e.Kind] {
		return model.ErrInvalidInput
	}
	if e.Ref == "" {
		return model.ErrInvalidInput
	}
	if e.StratumID == "" && e.RegionID == "" {
		return model.ErrInvalidInput
	}
	return nil
}

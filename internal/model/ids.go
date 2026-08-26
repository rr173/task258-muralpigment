package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// NewID 生成带前缀的随机标识符，例如 "prj_3f2a..."。
// 前缀用于区分实体类型，便于日志与调试。
func NewID(prefix string) string {
	seed := fmt.Sprintf("%s-%d-%s", prefix, time.Now().UnixNano(), randHex(8))
	return prefix + "_" + shortHash(seed)
}

// ContentHash 对区域导入内容做稳定哈希，用于幂等去重。
// 相同 label/depthGrid/geom 必然得到相同哈希，避免重复导入。
func ContentHash(label, depthGrid, geom string) string {
	raw := fmt.Sprintf("%s|%s|%s", strings.TrimSpace(label), strings.TrimSpace(depthGrid), strings.TrimSpace(geom))
	sum := sha256.Sum256([]byte(raw))
	return "h_" + hex.EncodeToString(sum[:])[:16]
}

// shortHash 返回任意字符串的 12 位十六进制短哈希。
func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:12]
}

// randHex 返回 n 个十六进制字符的随机串。
func randHex(n int) string {
	const chars = "0123456789abcdef"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[timeBasedIndex(i)%16]
	}
	return string(b)
}

// timeBasedIndex 仅用于生成随机十六进制位的简单映射，不构成安全随机源。
func timeBasedIndex(i int) int {
	v := int(time.Now().UnixNano())
	return (v>>(i%13) ^ (i * 2654435761)) & 0xf
}

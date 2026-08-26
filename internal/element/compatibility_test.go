package element

import (
	"testing"

	"task258-muralpigment/internal/model"
)

// TestScoreOriginal 验证 Hg/Pb 等传统矿物指纹显著匹配原始绘制层。
func TestScoreOriginal(t *testing.T) {
	feats := []model.ElementFeature{
		{Element: "Hg", WeightPct: 5, Unit: "%"},
		{Element: "Pb", WeightPct: 3, Unit: "%"},
	}
	r := ScoreCompatibility("s1", feats)
	if r.MissingUnit {
		t.Fatal("不应报告缺失单位")
	}
	if r.Best != model.KindOriginal {
		t.Fatalf("best=%s, want original", r.Best)
	}
	if !r.IsDominant() {
		t.Fatal("原始层应为显著主导")
	}
}

// TestScoreRepair 验证 Polymer/Ti 等现代材料匹配修补层。
func TestScoreRepair(t *testing.T) {
	feats := []model.ElementFeature{
		{Element: "Polymer", WeightPct: 12, Unit: "%"},
		{Element: "Ti", WeightPct: 4, Unit: "%"},
	}
	r := ScoreCompatibility("s2", feats)
	if r.Best != model.KindRepair {
		t.Fatalf("best=%s, want repair", r.Best)
	}
}

// TestScorePollution 验证生物标记匹配污染层。
func TestScorePollution(t *testing.T) {
	feats := []model.ElementFeature{
		{Element: "Fungal", WeightPct: 2, Unit: "%"},
		{Element: "N", WeightPct: 1, Unit: "%"},
	}
	r := ScoreCompatibility("s3", feats)
	if r.Best != model.KindPollution {
		t.Fatalf("best=%s, want pollution", r.Best)
	}
}

// TestScoreMissingUnit 验证缺失单位被标记。
func TestScoreMissingUnit(t *testing.T) {
	feats := []model.ElementFeature{
		{Element: "Hg", WeightPct: 5, Unit: ""},
	}
	r := ScoreCompatibility("s4", feats)
	if !r.MissingUnit {
		t.Fatal("应检测到缺失单位")
	}
}

// TestScoreEmpty 验证无特征时退化为候选。
func TestScoreEmpty(t *testing.T) {
	r := ScoreCompatibility("s5", nil)
	if r.Best != model.KindCandidate {
		t.Fatalf("best=%s, want candidate", r.Best)
	}
}

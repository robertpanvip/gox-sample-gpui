package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// TestConformanceRustVsGPUI 验证同一场景脚本在 rust(结构) 与 gpui 两端跑通，
// L1/L2 真实对比，L3 因两端无回读诚实标 UNSUPPORTED，总状态不记 Pass。
func TestConformanceRustVsGPUI(t *testing.T) {
	script := filepath.Join("..", "..", "testdata", "conformance", "checkout.flow.json")
	out := filepath.Join(t.TempDir(), "report.json")
	err := conformanceRun([]string{"-script", script, "-left", "rust", "-right", "gpui", "-out", out})
	if err != nil {
		t.Fatalf("conformanceRun: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("读取报告: %v", err)
	}
	var res ConformanceResult
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("解析报告: %v", err)
	}
	if res.Error != "" {
		t.Fatalf("报告含错误: %s", res.Error)
	}
	if !res.Left.ActionsOK || !res.Right.ActionsOK {
		t.Fatalf("动作执行失败: left=%v right=%v", res.Left.Error, res.Right.Error)
	}
	if res.Report == nil {
		t.Fatal("缺少四级对比报告")
	}
	levels := map[probe.ConformanceLevel]probe.ConformanceStatus{}
	for _, l := range res.Report.Levels {
		levels[l.Level] = l.Status
	}
	if levels[probe.LevelBehavior] != probe.ConfPASS {
		t.Errorf("L1 行为 = %s want PASS", levels[probe.LevelBehavior])
	}
	// rust/gpui 声明式 Load 都不做布局回流（Rect 全空），L2 必须诚实标
	// UNSUPPORTED，不能把 nil==nil 当"布局一致"的假 PASS。
	if levels[probe.LevelLayout] != probe.ConfUNSUPPORTED {
		t.Errorf("L2 布局 = %s want UNSUPPORTED（两端无回流数据）", levels[probe.LevelLayout])
	}
	if levels[probe.LevelVisual] != probe.ConfUNSUPPORTED {
		t.Errorf("L3 视觉 = %s want UNSUPPORTED（GPUI 无回读）", levels[probe.LevelVisual])
	}
	if res.Report.Status == "PASS" {
		t.Error("含 UNSUPPORTED 的总状态不得为 PASS")
	}
}

// TestConformanceSkiaVsGPU 验证两端都会 Draw 回流的组合，L2 布局可真实对比，
// L3 因跨渲染技术（cpu-raster vs gpu-offscreen）标 UNSUPPORTED 而非 FAIL。
func TestConformanceSkiaVsGPU(t *testing.T) {
	script := filepath.Join("..", "..", "testdata", "conformance", "checkout.flow.json")
	out := filepath.Join(t.TempDir(), "report.json")
	err := conformanceRun([]string{"-script", script, "-left", "skia", "-right", "gpu", "-rect_tol", "2", "-out", out})
	if err != nil {
		t.Fatalf("conformanceRun: %v", err)
	}
	raw, _ := os.ReadFile(out)
	var res ConformanceResult
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("解析报告: %v", err)
	}
	if res.Error != "" {
		t.Fatalf("报告含错误: %s", res.Error)
	}
	levels := map[probe.ConformanceLevel]probe.ConformanceLevelResult{}
	for _, l := range res.Report.Levels {
		levels[l.Level] = l
	}
	if levels[probe.LevelLayout].Status != probe.ConfPASS {
		t.Errorf("L2 布局 = %s want PASS（两端均回流，detail=%s）", levels[probe.LevelLayout].Status, levels[probe.LevelLayout].Detail)
	}
	if levels[probe.LevelVisual].Status != probe.ConfUNSUPPORTED {
		t.Errorf("L3 视觉 = %s want UNSUPPORTED（跨渲染技术）", levels[probe.LevelVisual].Status)
	}
}

// TestNewDriverGPUI 确认 gpui 后端已接入统一 newDriver（P0-3 的关键缺口）。
func TestNewDriverGPUI(t *testing.T) {
	d, err := newDriver("gpui")
	if err != nil {
		t.Fatalf("newDriver(gpui): %v", err)
	}
	defer d.Close()
	if d.Name() != "gpui" {
		t.Errorf("Name=%q want gpui", d.Name())
	}
	cap := d.Capabilities()
	if cap.Screenshot || cap.PixelReadback {
		t.Errorf("GPUI 不应声明截图/回读能力: %+v", cap)
	}
	if !cap.Tree || !cap.Layout {
		t.Errorf("GPUI 应支持树/布局观测: %+v", cap)
	}
}

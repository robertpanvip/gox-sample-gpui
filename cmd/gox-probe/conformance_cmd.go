package main

// conformance_cmd.go —— 阶段 4：跨 Backend 一致性命令族。
//
//	gox-probe conformance run -script flow.json -left rust -right gpui \
//	    -rect_tol 2 -out report.json
//
// 同一场景 + 同一动作脚本，分别在两个后端从初始态跑一遍，产出四级对比：
//   L1 行为 / L2 布局 / L3 视觉 / L4 性能。
// 不支持的能力由 core 的 probe.CompareConformance 诚实标 UNSUPPORTED，
// 不记 Pass；本命令不伪造截图、不把没比的项目算通过。
//
// 落点说明：本仓（gox-sample-gpui）的 go.work 同时纳入 rust/go 与 gpui/go，
// 是唯一能在同一进程装配双端的仓，故 conformance 命令放这里（P1-8 收敛）。

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

func cmdConformance(args []string) error {
	if len(args) == 0 || args[0] == "run" {
		return conformanceRun(argsIfRun(args))
	}
	return fmt.Errorf("未知 conformance 子命令 %q（可用 run）", args[0])
}

func argsIfRun(args []string) []string {
	if len(args) > 0 && args[0] == "run" {
		return args[1:]
	}
	return args
}

// conformanceSide 是一端跑完脚本后的观测。
type conformanceSide struct {
	Backend      string                     `json:"backend"`
	Capabilities probe.Capabilities         `json:"capabilities"`
	Snapshots    map[string]*probe.Snapshot `json:"snapshots,omitempty"`
	Asserts      []probe.AssertResult       `json:"asserts,omitempty"`
	AssertsOK    bool                       `json:"asserts_ok"`
	AssertsMsg   string                     `json:"asserts_msg,omitempty"`
	ActionsOK    bool                       `json:"actions_ok"`
	Error        string                     `json:"error,omitempty"`
}

// ConformanceResult 是 conformance run 的结构化输出。
type ConformanceResult struct {
	Scenario string                        `json:"scenario"`
	Left     conformanceSide               `json:"left"`
	Right    conformanceSide               `json:"right"`
	Report   *probe.ConformanceReport      `json:"report,omitempty"`
	Error    string                        `json:"error,omitempty"`
	// Status 与 report 一致，便于 CI 直接判退出码：UNSUPPORTED 不视为通过。
	Status string `json:"status"`
}

func conformanceRun(args []string) error {
	fs := flag.NewFlagSet("conformance run", flag.ContinueOnError)
	script := fs.String("script", "", "结构化脚本 JSON（含 scene/actions/assertions）")
	leftName := fs.String("left", "rust", "左端后端（默认 rust）")
	rightName := fs.String("right", "gpui", "右端后端（默认 gpui）")
	rectTol := fs.Float64("rect_tol", 2, "L2 布局容差（CSS 像素）")
	pixelTol := fs.Float64("pixel_tol", 0, "L3 像素容差")
	byOrder := fs.Bool("by_order", false, "L2 按 DFS 顺序比对（无稳定身份时）")
	out := fs.String("out", "", "结果 JSON 输出路径")
	fs.Parse(args)

	result := &ConformanceResult{Status: "FAIL"}
	if *script == "" {
		return writeErr(*out, result, "缺少 -script")
	}
	raw, err := os.ReadFile(*script)
	if err != nil {
		return writeErr(*out, result, fmt.Sprintf("读取脚本 %s: %v", *script, err))
	}
	var flow Flow
	if err := json.Unmarshal(raw, &flow); err != nil {
		return writeErr(*out, result, fmt.Sprintf("解析脚本 %s: %v", *script, err))
	}
	if flow.Scene.Viewport == nil || len(flow.Scene.Viewport) < 2 {
		return writeErr(*out, result, "脚本缺少 scene.viewport=[w,h]")
	}
	w, h := flow.Scene.Viewport[0], flow.Scene.Viewport[1]
	result.Scenario = *script

	// 两端 Load 同一棵树实例：MeasuredSize 按 NodeID 全局索引，只有同一棵树
	// 的回流结果才能被两端共享观测；各自 BuildScene 会得到不同 ID，导致一端
	// 有 Rect、另一端 nil 的假差异。声明式场景无响应式副作用，共享树安全。
	sharedRoot := probe.BuildScene(flow.Scene.Root)

	// 分别构造两端驱动；两端都 Load 同一棵 sharedRoot。
	runSide := func(name string) (*conformanceSide, *probe.Snapshot, error) {
		drv, err := newDriver(name)
		if err != nil {
			return nil, nil, err
		}
		defer drv.Close()
		side := &conformanceSide{Backend: name, Capabilities: drv.Capabilities(), Snapshots: map[string]*probe.Snapshot{}, ActionsOK: true}

		// conformance 强制 with_tree；截图仅在本端声明可回读时请求，避免 GPUI 无回读被记失败。
		cap := drv.Capabilities()
		wantShot := cap.Screenshot && (cap.PixelReadback || cap.Readback)
		if err := drv.Load(sharedRoot, w, h); err != nil {
			return side, nil, fmt.Errorf("Load: %v", err)
		}
		snapOpts := probe.SnapshotOpts{WithTree: true, Screenshot: wantShot}
		begin, err := drv.Snapshot(snapOpts)
		if err != nil {
			return side, nil, fmt.Errorf("snapshot @begin: %v", err)
		}
		side.Snapshots["@begin"] = begin

		for i, a := range flow.Actions {
			if err := drv.Apply(a); err != nil {
				side.ActionsOK = false
				return side, nil, fmt.Errorf("action[%d] %s: %v", i, a.Kind, err)
			}
		}
		after, err := drv.Snapshot(snapOpts)
		if err != nil {
			return side, nil, fmt.Errorf("snapshot after: %v", err)
		}
		side.Snapshots["after"] = after

		if len(flow.Assertions) > 0 {
			side.Asserts = probe.AssertAll(after, flow.Assertions)
			side.AssertsOK, side.AssertsMsg = probe.AssertAllPass(side.Asserts)
		}
		return side, after, nil
	}

	left, leftSnap, err := runSide(*leftName)
	if err != nil {
		left = orSide(left, *leftName)
		left.Error = err.Error()
		result.Left = *left
		result.Error = "left: " + err.Error()
		return writeJSON(*out, result)
	}
	result.Left = *left

	right, rightSnap, err := runSide(*rightName)
	if err != nil {
		right = orSide(right, *rightName)
		right.Error = err.Error()
		result.Right = *right
		result.Error = "right: " + err.Error()
		return writeJSON(*out, result)
	}
	result.Right = *right

	// 两端都跑通才做四级对比；core 保证 Unsupported 不被记 Pass。
	cfg := probe.ConformanceConfig{RectTol: *rectTol, PixelTol: *pixelTol, ByOrder: *byOrder, NoBehavior: len(flow.Assertions) == 0}
	rep := probe.CompareConformance(*script, leftSnap, rightSnap, left.Capabilities, right.Capabilities, flow.Assertions, cfg)
	result.Report = rep
	result.Status = string(rep.Status)
	return writeJSON(*out, result)
}

func orSide(s *conformanceSide, name string) *conformanceSide {
	if s != nil {
		return s
	}
	return &conformanceSide{Backend: name, Snapshots: map[string]*probe.Snapshot{}, ActionsOK: false}
}

func writeErr(out string, result *ConformanceResult, msg string) error {
	result.Error = msg
	result.Status = "FAIL"
	return writeJSON(out, result)
}

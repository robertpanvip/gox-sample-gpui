// Gox 桌面 Demo —— PULSE 实时数据看板（GPUI 后端版）
// 与 rust 后端版同一份场景树/signal/控件，渲染端换成 Zed GPUI（社区版
// gpui-ce）：GRX3 全量帧 + GRX3D 增量 delta → GPUI 镜像 Entity patch。
// 演示：signal 源 + computed 派生 + 预制控件库 + click 事件 + goroutine 数据流。
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	gpb "github.com/gox-projects/gox-backend-gpui/go"
	gxapp "github.com/robertpanvip/gox-core/runtime/app"
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

// Brand 品牌标题（业务专属，不进通用控件库）。
func Brand(props gxscene.Props) *gxscene.Instance {
	return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "div"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "column", Key: "flex-direction"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "6", Key: "gap"}, gxscene.Op{Code: gxscene.OpElem, Arg: "div"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#eef3fb", Key: "color"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "30", Key: "font-size"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "bold", Key: "weight"}, gxscene.Op{Code: gxscene.OpChildText, Arg: "PULSE"}, gxscene.Op{Code: gxscene.OpClose}, gxscene.Op{Code: gxscene.OpElem, Arg: "div"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#6b7a94", Key: "color"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "13", Key: "font-size"}, gxscene.Op{Code: gxscene.OpChildText, Arg: "Real-time signal dashboard · widgets"}, gxscene.Op{Code: gxscene.OpClose}, gxscene.Op{Code: gxscene.OpClose}}, N: 0})
}

// newPulseApp 构造 PULSE 看板的 signal 与 build，供桌面运行与离屏测试共用同一份真实场景树。
// count/name 以返回值暴露，桌面模式的数据流 goroutine 仍可写 signal。
func newPulseApp() (build func() any, count signal.Signal[int], name signal.Signal[string]) {
	count = signal.New(42)
	name = signal.New("operator")
	doubled := signal.Computed(func() int { return count() * 2 })
	loadPct := signal.Computed(func() int { return (count() % 50) * 2 })

	// 紧凑单行规避 GX 编译器跨行缩进边界；signal 写用 () 显式读。
	// 所有按钮/卡片/徽章/进度条/输入框均来自后端预制 widgets 库——JSX 只描述语义。
	build = func() any {
		return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "div"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#0b1020", Key: "bg"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "640", Key: "height"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "28", Key: "padding"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "column", Key: "flex-direction"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "18", Key: "gap"}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.row", Slot: 0}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.row", Slot: 1}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.card", Slot: 2}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.card", Slot: 3}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.row", Slot: 4}, gxscene.Op{Code: gxscene.OpClose}}, N: 5}, func() any {
			return widgets.Row(gxscene.Props{"gap": "12", "align": "center", "justify": "space-between", "children": func() any {
				return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpComp, Arg: "Brand", Slot: 0}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.badge", Slot: 1}, gxscene.Op{Code: gxscene.OpClose}}, N: 2}, func() any { return Brand(gxscene.Props{}) }, func() any { return widgets.Badge(gxscene.Props{"label": "LIVE", "tone": "green", "dot": true}) })
			}})
		}, func() any {
			return widgets.Row(gxscene.Props{"gap": "14", "children": func() any {
				return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.card", Slot: 0}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.card", Slot: 1}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.card", Slot: 2}, gxscene.Op{Code: gxscene.OpClose}}, N: 3}, func() any {
					return widgets.Card(gxscene.Props{"title": "REQUESTS", "tone": "cyan", "width": "196", "children": func() any {
						return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpElem, Arg: "b"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#2dd4bf", Key: "color"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "34", Key: "font-size"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "bold", Key: "weight"}, gxscene.Op{Code: gxscene.OpDynChild, Slot: 0}, gxscene.Op{Code: gxscene.OpClose}, gxscene.Op{Code: gxscene.OpClose}}, N: 1}, func() any { return fmt.Sprint(count()) })
					}})
				}, func() any {
					return widgets.Card(gxscene.Props{"title": "THROUGHPUT", "tone": "purple", "width": "196", "children": func() any {
						return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpElem, Arg: "b"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#a78bfa", Key: "color"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "34", Key: "font-size"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "bold", Key: "weight"}, gxscene.Op{Code: gxscene.OpDynChild, Slot: 0}, gxscene.Op{Code: gxscene.OpClose}, gxscene.Op{Code: gxscene.OpClose}}, N: 1}, func() any { return fmt.Sprint(doubled()) })
					}})
				}, func() any {
					return widgets.Card(gxscene.Props{"title": "UPTIME", "tone": "orange", "width": "196", "children": func() any {
						return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpElem, Arg: "b"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#fb923c", Key: "color"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "34", Key: "font-size"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "bold", Key: "weight"}, gxscene.Op{Code: gxscene.OpChildText, Arg: "99.98%"}, gxscene.Op{Code: gxscene.OpClose}, gxscene.Op{Code: gxscene.OpClose}}, N: 0})
					}})
				})
			}})
		}, func() any {
			return widgets.Card(gxscene.Props{"title": "SYSTEM LOAD", "tone": "info", "width": "624", "children": func() any {
				return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.progress", Slot: 0}, gxscene.Op{Code: gxscene.OpClose}}, N: 1}, func() any {
					return widgets.Progress(gxscene.Props{"value": func() any { return loadPct() }, "width": "560", "tone": "cyan", "label": func() any { return fmt.Sprint(loadPct()) + "%" }})
				})
			}})
		}, func() any {
			return widgets.Card(gxscene.Props{"title": "OPERATOR CONSOLE", "tone": "primary", "width": "624", "children": func() any {
				return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.input", Slot: 0}, gxscene.Op{Code: gxscene.OpElem, Arg: "span"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "#8b9bb4", Key: "color"}, gxscene.Op{Code: gxscene.OpAttr, Arg: "13", Key: "font-size"}, gxscene.Op{Code: gxscene.OpChildText, Arg: "Hello, "}, gxscene.Op{Code: gxscene.OpDynChild, Slot: 1}, gxscene.Op{Code: gxscene.OpChildText, Arg: " — the text box is backed by a signal (type and press backspace)."}, gxscene.Op{Code: gxscene.OpClose}, gxscene.Op{Code: gxscene.OpClose}}, N: 2}, func() any {
					return widgets.Input(gxscene.Props{"id": "operator", "value": func() any { return name() }, "placeholder": "Type your name…", "width": "300", "onInput": func() any { return widgets.BindInput(func(s string) { name(s) }) }})
				}, func() any { return name() })
			}})
		}, func() any {
			return widgets.Row(gxscene.Props{"gap": "12", "children": func() any {
				return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{gxscene.Op{Code: gxscene.OpElem, Arg: "#frag"}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.button", Slot: 0}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.button", Slot: 1}, gxscene.Op{Code: gxscene.OpComp, Arg: "widgets.button", Slot: 2}, gxscene.Op{Code: gxscene.OpClose}}, N: 3}, func() any {
					return widgets.Button(gxscene.Props{"label": "+ BOOST", "variant": "primary", "onClick": func() any { return gxscene.Handler(func(ctx gxscene.EventContext) { count(count() + 10) }) }})
				}, func() any {
					return widgets.Button(gxscene.Props{"label": "- RESET", "variant": "secondary", "onClick": func() any { return gxscene.Handler(func(ctx gxscene.EventContext) { count(count() - 10) }) }})
				}, func() any {
					return widgets.Button(gxscene.Props{"label": "CLEAR", "variant": "danger", "onClick": func() any { return gxscene.Handler(func(ctx gxscene.EventContext) { name("") }) }})
				})
			}})
		})
	}
	return build, count, name
}

func main() {
	flag.Parse()
	// GPUI 后端无离屏渲染能力（真实窗口需要显示器/桌面会话）。

	build, count, _ := newPulseApp()

	// 模拟实时数据流：每 1.4 秒 +1。
	go func() {
		for {
			time.Sleep(1400 * time.Millisecond)
			count(count() + 1)
		}
	}()

	// GPUI 后端装配：gx.use(Backend) → Use(接口值) + 逐窗 Render；后端按
	// gxapp.Backend 接口形状注入，核心零依赖具体后端。
	handle := gxapp.Use(gpb.NewBackend())

	app, err := handle.Render(build, gxapp.WindowConfig{Title: "PULSE Dashboard", Width: 760, Height: 640})
	if err != nil {
		panic(err)
	}
	defer handle.Close() // Handle.Close 级联：窗口 Close + 后端 Shutdown

	// rustbackend 专属扩展（BindApp 增量流 / SetDispatcher 输入映射）按能力
	// 经 WindowOf 取回窗口实例后调用——接入层接口保持后端无关。
	win := handle.WindowOf(app).(*gpb.Window)

	// 增量动作流接线：Render 后建立基线，之后 signal 更新走 GRX3 delta。
	win.BindApp(app)

	// 输入接线：GPUI 回传事件映射（kind/text/mods 协议与 rust 后端一致）。
	// 注：GPUI v1 无 IME 事件，文本输入经 key 事件字符透传（key_name 已映射）。
	win.SetDispatcher(func(ev gpb.InputEvent) {
		if os.Getenv("GX_EVLOG") != "" { fmt.Printf("[ev] kind=%q event=%q text=%q node=%q mods=%q x=%v y=%v\n", ev.Kind, ev.Event, ev.Text, ev.NodeID, ev.Mods, ev.X, ev.Y) }

		if ev.Kind == "key" && ev.Event == "down" && ev.Mods == "" && ev.Text != "" {
			for _, ch := range ev.Text {
				widgets.InputChar(focusedInput(app), ch)
			}
			return
		}
		if ev.Kind == "key" && ev.Text == "Backspace" {
			widgets.InputBackspace(focusedInput(app))
			return
		}
		switch ev.Kind {
		case "ime_commit":
			widgets.ClearPreedit() // 上屏前清掉未上屏的组字预览
			for _, ch := range ev.Text {
				widgets.InputChar(focusedInput(app), ch)
			}
		case "ime_preedit":
			// 组字态：未上屏的临时串交给预制 Input 显示层（不进 value/onInput）。
			widgets.InputPreedit(focusedInput(app), ev.Text)
		case "focus":
			widgets.Focus(findNode(app, ev.NodeID))
		case "backspace":
			widgets.InputBackspace(focusedInput(app))
		case "click":
			// 点击接线：后端已做命中测试（NodeID），按 skia-gallery 同一翻译层
			// 模式冒泡派发 onClick（此前缺失导致按钮 onClick 全部失灵）。
			if n := findNode(app, ev.NodeID); n != nil {
				// 点击聚焦语义（同浏览器）：点输入框聚焦，点其他区域失焦。
				widgets.Focus(n)
				n.DispatchBubble("onClick", gxscene.EventContext{
					Raw: "gpui-pointer",
					Synthetic: &gxscene.SyntheticEvent{
						Type:          gxscene.EvClick,
						NativeName:    "onClick",
						Target:        n,
						CurrentTarget: n,
						X:             float64(ev.X),
						Y:             float64(ev.Y),
					},
				})
			}
		}
	})

	handle.Run() // Host 唯一主循环（P4 目标态）：app.Run 退化为 no-op，必须走 Handle.Run
}

// findNode 在当前帧场景树里按 NodeID 找节点（焦点事件定位用）。
func findNode(app *gxapp.App, id string) *gxscene.Node {
	return findNodeIn(app.Instance().Root(), id)
}

func findNodeIn(n *gxscene.Node, id string) *gxscene.Node {
	if n == nil {
		return nil
	}
	if n.ID.String() == id {
		return n
	}
	for _, c := range n.Children {
		if hit := findNodeIn(c, id); hit != nil {
			return hit
		}
	}
	return nil
}

// focusedInput 从当前帧取回聚焦的输入框节点。
func focusedInput(app *gxapp.App) *gxscene.Node {
	return widgets.FocusedInputIn(app.Instance().Root())
}

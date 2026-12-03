// filepicker-demo —— AppleFilePicker 的真实 GPUI 桌面端验证程序。
//
// 启动一个 GPUI 窗口，常开一个 Finder 风格文件选择器；数据源用真实磁盘目录
// （默认 gox-core/widgets，可用 GX_DIR 覆盖）。配合 xvfb + scrot 截图验证
// 桌面端像素输出——不依赖 mock，组件与线上完全同一份代码。
//
//	GX_SHOT_MS=0 xvfb-run -a go run . &
//	sleep 3 && scrot /tmp/filepicker.png
package main

import (
	"os"
	"runtime"
	"strconv"
	"time"

	gpb "github.com/gox-projects/gox-backend-gpui/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

func init() { runtime.LockOSThread() }

const W = 1024
const H = 720

func main() {
	if os.Getenv("GX_THEME") == "light" {
		widgets.SetTheme(widgets.LightTheme)
	} else {
		widgets.SetTheme(widgets.DarkTheme)
	}

	dir := os.Getenv("GX_DIR")
	if dir == "" {
		dir = "../../../gox-core/widgets"
	}
	// 默认不过滤：展示各类文件及其类型图标。可用 GX_FILTER 演示扩展名过滤。
	opts := widgets.FileOptions{}
	if f := os.Getenv("GX_FILTER"); f != "" {
		opts.Filters = []string{f}
	}
	// GX_MULTI=1 开启多选（对齐 FileOptions.Multiple）：普通单击替换、⌘/Ctrl 切换、Shift 范围。
	opts.Multiple = os.Getenv("GX_MULTI") == "1"
	st := widgets.NewAppleFilePickerState(dir, opts)
	st.Show()

	handle := app.Use(gpb.NewBackend())
	build := func() any {
		return widgets.AppleFilePicker(scene.Props{
			"state": st,
			"title": "打开源文件",
			"onPick": widgets.BindPick(func(paths []string) {
				for _, p := range paths {
					os.Stderr.WriteString("picked: " + p + "\n")
				}
			}),
		})
	}
	winW, winH := W, H
	if v := os.Getenv("GX_DPR"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d > 1 {
			winW, winH = W*d, H*d
		}
	}
	a, err := handle.Render(build, app.WindowConfig{Title: "Apple File Picker", Width: winW, Height: winH})
	if err != nil {
		panic(err)
	}
	defer handle.Close()

	win := handle.WindowOf(a).(app.HostedWindow)
	if v := os.Getenv("GX_SHOT_MS"); v != "" {
		ms, _ := strconv.Atoi(v)
		if ms > 0 {
			go func() {
				time.Sleep(time.Duration(ms) * time.Millisecond)
				_ = win.Close()
			}()
		}
	}
	handle.Run()
}

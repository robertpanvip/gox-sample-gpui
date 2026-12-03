# AppleFilePicker · 桌面端验证 Demo

`gox-core/widgets/AppleFilePicker` 的真实 GPUI 桌面端验证程序。这个组件是**纯场景树自绘**的苹果 Finder 风格文件选择器——不用系统原生对话框，`os.ReadDir` 读真实磁盘，Web / GPUI 桌面 / Skia 三端共用同一份 GX 源码。

## 运行

```bash
cd examples/filepicker-demo
go run .                       # 深色主题，扫描 ../gox-core/widgets
GX_THEME=light go run .        # 浅色主题
GX_DIR=/path/to/dir go run .   # 指定扫描目录
```

真机（有显示）直接跑；无显示环境用 xvfb + scrot 截图：

```bash
xvfb-run -a -s "-screen 0 1024x720x24" bash -c '
  export LD_LIBRARY_PATH=/workspace/gox-backend-gpui/target/release:$LD_LIBRARY_PATH
  go run . & sleep 5; scrot -o /tmp/filepicker.png; kill %1
'
```

## 组件 API（在业务里使用）

```go
st := widgets.NewAppleFilePickerState("", widgets.FileOptions{
    Multiple: true,
    Filters:  []string{".png", ".jpg"},
    // Directory: true, // 只选目录
})
picker := widgets.AppleFilePicker(scene.Props{
    "state":    st,
    "title":    "打开图片",
    "onPick":   widgets.BindPick(func(paths []string) { /* 回传选中路径 */ }),
    "onCancel": scene.Handler(func(scene.EventContext) {}),
})
st.Show() // 打开；st.Close() 关闭
```

- `state`：`*AppleFilePickerState`，持响应式状态（目录/搜索/选中/滚动/导航历史）
- `onPick`：`BindPick` 包装，选中路径从 `Data["paths"]` 取
- `onCancel`：取消回传
- `maskClosable bool`：点遮罩关闭（默认 false）
- `width`/`height`：面板尺寸（默认 760×480）

## 交互

- 单击行选中；双击目录进入、双击文件确认
- 返回/前进按钮沿导航历史移动
- 搜索框实时过滤当前目录（`SetQuery` → 重新读盘过滤）
- 侧边栏收藏：主目录 / 桌面 / 文稿 / 下载
- 底部取消 / 打开

## 已知限制（如实记录）

- GPUI 后端对场景根节点未做 `flexGrow` 撑高，浮层面板在桌面端贴视口顶部显示而非垂直居中；功能完整、无裁切。Skia 后端有 `gx-role=modal` 画布级居中。这是后端布局差异，不影响文件浏览/选择语义。
- 搜索框用自绘 `input` + `BindInput` 接收文本，焦点/IME 走 widgets.Input 同一套链路。

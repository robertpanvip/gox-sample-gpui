# AppleFilePicker · 桌面端验证 Demo

`gox-core/widgets/AppleFilePicker` 的真实 GPUI 桌面端验证程序。这个组件是**纯场景树自绘**的苹果 Finder 风格文件选择器——不用系统原生对话框，`os.ReadDir` 读真实磁盘，Web / GPUI 桌面 / Skia 三端共用同一份 GX 源码。

## 运行

```bash
cd examples/filepicker-demo
go run .                       # 深色主题，扫描 ../gox-core/widgets
GX_THEME=light go run .        # 浅色主题
GX_DIR=/path/to/dir go run .   # 指定扫描目录
GX_MULTI=1 go run .            # 多选模式
GX_TYPE=window go run .        # type=window 独立新窗口形态（铺满整扇窗口）
```

## type 字段：modal vs window

`Modal` 与 `AppleFilePicker` 都支持 `type` 字段（协议层语义，默认 `"modal"`）：

- **`type="modal"`**（默认）：窗口内遮罩居中的浮动面板，带 scrim、圆角、阴影。
- **`type="window"`**：独立新窗口的内容根——无 scrim、面板宽度撑满窗口，但**面板外观与 modal 完全一致**（同样的圆角/边框/阴影/标题栏/内边距，只是少了遮罩）。组件本身仍是纯场景树，开 OS 窗口由宿主层 `widgets.OpenFilePickerWindow` / `widgets.OpenModalWindow` 完成（内部走 `handle.Render` + 回调里 `CloseWindow`，默认 `Decorated=false` + `Transparent=true` 让圆角外侧透出桌面）。

```go
handle := app.Use(gpb.NewBackend())
st := widgets.NewAppleFilePickerState(dir, widgets.FileOptions{Multiple: true})
a, err := widgets.OpenFilePickerWindow(handle, st, app.WindowConfig{
    Title: "打开图片", Width: 900, Height: 620, Resizable: true,
    Decorated: app.NoDecorations(), // 无系统边框，用组件自绘交通灯
}, widgets.FilePickerWindowOptions{
    Title:   "打开图片",
    OnPick:  func(paths []string) { /* ... */ },
    OnCancel: func() { /* ... */ },
})
handle.Run() // 与其它窗口共用唯一主循环；确认/取消后自动关掉这扇窗口
```

> 因为 FilePicker 本质是 modal 形态的对话框，把 `type` 语义放在 Modal 协议层后，
> 任何基于 modal 的对话框都能用同一套 `type=window` 变成独立窗口，无需各自重画。

`GX_TYPE=window` 走的就是上面这条 helper 路径，可用 xvfb + scrot 验证像素输出。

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
- `width`/`height`：面板宽度（默认 760）；高度可选——显式传则固定为最大值，不传则 modal 形态按文件数自适应（见「面板高度自适应」）

## 交互

**单选（`Multiple: false`，默认）**
- 单击行选中（忽略修饰键）；双击目录进入、双击文件确认并回传单路径

**多选（`Multiple: true`，对齐 FilePicker 契约）**
- 普通单击：替换选择（只选当前项）
- ⌘ / Ctrl 单击：切换该项（加入或移出选中集）
- Shift 单击：选中从锚点到当前项的连续区间（按当前列表顺序）
- 双击文件：把该项并入选中集后确认，回传完整路径列表
- 底部显示「已选择 N 项」；导航换目录自动清空选中集
- 回传仍走 `BindPick`，`Data["paths"]` 是多路径 `[]string`，与系统 `FilePicker` 完全一致

**通用**
- 返回/前进按钮沿导航历史移动
- 搜索框实时过滤当前目录（`SetQuery` → 重新读盘过滤，不清空选中）
- 侧边栏收藏：主目录 / 桌面 / 文稿 / 下载
- 底部取消 / 打开

## 文件类型图标

文件列表每项前的图标**全部为无背景板的品牌色剪影**，取自 simple-icons 与 VS Code material 官方矢量路径，和市面上的通用图标一致，整套风格统一。渲染走 `tone="original"` 保留 SVG 自带色、不注入覆盖色；不同图标的 viewBox（16/24/32）由渲染器按 `size/max(viewBox)` 自动归一化到相同显示尺寸。

- **官方 logo 图标（18 种）**：Java 橙红咖啡杯、Python 蓝双蛇、Go 青 gopher 标、JS 黄方块黑 `JS`、TS 蓝方块 `TS`、Vue 绿三角、PHP 紫象、Ruby 红宝石、Swift 橙鸟、Kotlin 紫 `K`、Rust 齿轮、C 蓝标、HTML 橙 `5`、CSS 紫 `CSS3`、JSON 黄 `{}`、XML 蓝 `</>`、Markdown 蓝 `M↓`、Git 橙标。路径取自 simple-icons，品牌色写死在 SVG 里。
- **文档类官方图标**：Word（蓝 `W`）、Excel（绿 `X`）、PPT（橙红 `P`）、PDF（红 Adobe 标）——VS Code material 风格的折角文档 + 挖空字母。
- **通用文件类图标（全部 material 官方剪影）**：目录用黄色立体文件夹；音频用红色圆底白音符；视频用橙色电影胶片；图片用青色折角文档 + 山峰；文本用蓝色折角文档 + 横线；CSV 用绿色表格；压缩包用黄绿拉链；数据库用黄色数据柱；字体用红色 `A`；二进制/可执行文件用橙红窗口；YAML/TOML 用红色折角文档；电子书用绿色书页；设计稿用 Figma 官方彩色标；Shell 用橙色终端。
- **GX 专属**：`.gx` 是 gox 项目手写源文件（编译生成 `.go`），有专属的紫色折角文档 + 白色 **GX** 剪影图标（gox 自创，无市面通用 logo）。
- 图标由 `widgets/iconSet.gx` 的 `IconFileXxx` 具名组件与 `runtime/icon/builtin.go` 内置表共用同一份 SVG（测试逐字节校验一致）。按扩展名映射，未识别的回退通用 `doc`，目录用黄色文件夹图标。
- 图标名走内置别名表（`".vue" → file-vue`、`".gx" → file-gx` 等），业务侧文件树可直接用 `widgets.Icon(scene.Props{"name": "file-vue", "size": 20, "tone": "original"})` 复用同一套图标。

文件行的图标槽位宽 16（贴合 16px 图标）+ `gap=8`，图标到文字间距约 8px；列头用同样的占位宽 + gap，表头「名称」与各文件名左边缘逐像素对齐（截图测量误差 ≤2px）。

`GX_DIR=/tmp/fp-official GX_TYPE=window go run .` 配合 xvfb + scrot 可看到官方 logo 图标效果（见 `filepicker-official.png`）；`GX_DIR=/tmp/fp-office` 看 Word/Excel/PPT/PDF 文档图标；`GX_DIR=/tmp/fp-media` 看黄色文件夹 / 橙色胶片 / 红色音符（见 `fp-media-light.png`、`fp-media-dark.png`）；`GX_DIR=/tmp/fp-unify` 看全套统一剪影图标（见 `fp-unified-light.png`、`fp-unified-part2.png`，分别为浅色/暗色主题）；`fp-gap-light.png` 为图标文字间距收紧后的效果。

## 搜索框（macOS Finder 风格）

顶部搜索框对齐 macOS Finder：`RadiusPill` 胶囊圆角、左侧 `search` 放大镜图标、占位符「搜索」用 muted 灰、有输入时文字转 normal 色并出现灰底白叉清除按钮（`gx-role=fp-search-clear`，点击 `SetQuery("")`）、聚焦时蓝色强调描边（`focusToken` 判定）。保留 `gx-role=fp-search` + `gx-input-id`，焦点/IME 走 widgets.Input 同一套链路，实时过滤当前目录。见 `fp-search-light.png`（空态胶囊 + 放大镜 + 占位符）与 `fp-search-dark.png`（输入态清除按钮，暗色主题）。

## 面板高度自适应（modal）

modal 形态未显式传 `height` 时，面板高度随当前文件数自适应：`176（标题栏44+工具栏48+列头28+底栏56）+ 文件数×34`，clamp 到 `[210, 480]`，超出 480 时列表 `overflow=scroll` 滚动、底栏钉在底部。搜索过滤后文件变少，弹窗自动收矮贴合内容，不再留下大片空白（见 `fp-adaptive-few.png`：1 项时 210px；`fp-adaptive-many.png`：多项时到上限 480px 并滚动）。显式传 `height` 则固定为该值（兼容既有契约）；`type=window` 形态由窗口尺寸决定，不受此逻辑影响。

> 实现约束：GPUI 后端不处理 `flex-grow`，固定面板高度会强制列表区填满、无法单独收缩列表，因此改为按内容计算面板高度（唯一可行路径）。侧边栏加了 `overflow=scroll`，极矮面板下收藏项可滚动而不丢失。

## 已知限制（如实记录）

- GPUI 后端对场景根节点未做 `flexGrow` 撑高，`type=modal` 浮层面板在桌面端贴视口顶部显示而非垂直居中；功能完整、无裁切。Skia 后端有 `gx-role=modal` 画布级居中。这是后端布局差异，不影响文件浏览/选择语义。
- `type=window` 形态下，`OpenFilePickerWindow` 把 `cfg.Height` 传给面板作为明确高度约束，使 `overflow=scroll` 生效、底部「取消/打开」按钮钉在窗口底部；真实 xvfb + scrot 截图已验证（见 `filepicker-window.png`）。若不用 helper 而直接把 `type=window` 组件塞进其它容器，需自行给容器高度或依赖 flexGrow。
- 搜索框是自绘 `input` + `BindInput`（非 widgets.Input 预制组件），但复用了同一套焦点/IME 链路与苹果视觉 token，见上文「搜索框」小节。

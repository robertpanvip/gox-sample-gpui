#!/usr/bin/env bash
# 构建本 demo 的 GPUI 渲染后端（gox-backend-gpui cdylib）。
#
# 前置：sibling 目录存在 gox-backend-gpui 克隆（与 gox-core 并列）：
#   git clone https://github.com/robertpanvip/gox-backend-gpui.git ../gox-backend-gpui
# 产物：../gox-backend-gpui/target/release/libgox_backend_gpui.so
#
# desktop-demo 经 cgo 静态链接符号、运行时加载 .so——用 LD_LIBRARY_PATH 指向
# target/release 运行：LD_LIBRARY_PATH=../gox-backend-gpui/target/release ./desktop-demo
set -euo pipefail
cd "$(dirname "$0")/../../gox-backend-gpui" || {
  echo "错误：找不到 ../gox-backend-gpui 克隆（见脚本头部前置说明）" >&2
  exit 1
}
echo "== cargo build --release (gpui-ce 全栈，首次约 5-8 分钟) =="
cargo build --release
echo ""
echo "产物: $(pwd)/target/release/libgox_backend_gpui.so"
echo "运行示例:"
echo "  cd ../gox-sample-gpui/examples/desktop-demo"
echo "  go build -o gox-pulse-gpui ."
echo "  LD_LIBRARY_PATH=../../../gox-backend-gpui/target/release ./gox-pulse-gpui"

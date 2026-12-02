#!/usr/bin/env bash
# 阶段 4「跨后端一致性」统一验证入口。
#
# 用 gox-probe conformance run 让同一场景脚本分别跑两端，输出四级对比：
#   - L1 行为 / L2 布局 / L3 视觉 / L4 性能（分别统计，不判定）
#   - 不支持的能力标 UNSUPPORTED，绝不冒充 Pass；
#   - 总体状态取最坏级别，含 UNSUPPORTED 时不整体报 PASS。
#
# 用法：
#   bash scripts/e2e/run_conformance.sh
#   GOX_REPORT_JSON=/tmp/conf.json bash scripts/e2e/run_conformance.sh
# 退出码：任一 FAIL 返回 1，否则 0（UNSUPPORTED/SKIP 单独计数，不冒充成功）。
set -u

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

PROBE_BIN="${GOX_PROBE_BIN:-$REPO_ROOT/.gox-probe-conf}"
# GPUI 后端 cgo 动态库
GPUI_LIB="${GOX_GPUI_LIB:-/workspace/gox-backend-gpui/target/release}"
export LD_LIBRARY_PATH="$GPUI_LIB:${LD_LIBRARY_PATH:-}"

go build -o "$PROBE_BIN" ./cmd/gox-probe/ || exit 1

# 场景 | 左端 | 右端 | 期望总体状态
# 两组总体都 UNSUPPORTED（诚实）：
#   - rust/gpui：L1 行为 PASS；L2 两端无回流→UNSUPPORTED；L3 无回读→UNSUPPORTED
#   - skia/gpu ：L1 PASS；L2 两端回流→PASS；L3 跨渲染技术→UNSUPPORTED
CASES="
testdata/conformance/checkout.flow.json|rust|gpui|UNSUPPORTED
testdata/conformance/checkout.flow.json|skia|gpu|UNSUPPORTED
"

PASS=0; FAIL=0; SKIP=0; UNSUPPORTED=0; NOT_RUN=0
REPORT_LINES=""; FAILED=""
record() {
  local mod="$1" status="$2" reason="$3"
  REPORT_LINES="${REPORT_LINES}${mod}|${status}|${reason}\n"
  case "$status" in
    PASS) PASS=$((PASS+1)) ;;
    FAIL) FAIL=$((FAIL+1)); FAILED="$FAILED $mod" ;;
    SKIP) SKIP=$((SKIP+1)) ;;
    UNSUPPORTED) UNSUPPORTED=$((UNSUPPORTED+1)) ;;
    NOT_RUN) NOT_RUN=$((NOT_RUN+1)) ;;
  esac
}

while IFS='|' read -r script left right expect; do
  [ -z "$script" ] && continue
  name="$left-vs-$right"
  echo ""
  echo "============ conformance: $name ($script) ============"
  result="/tmp/gox-conf-$(echo "$name" | tr '/' '-').json"
  "$PROBE_BIN" conformance run -script "$script" -left "$left" -right "$right" -rect_tol 2 -out "$result" >/tmp/gox-conf.out 2>/tmp/gox-conf.err
  rc=$?
  status=$(python3 -c "import json;print(json.load(open('$result')).get('status','FAIL'))" 2>/dev/null || echo FAIL)
  if [ "$rc" -ne 0 ]; then
    echo ">>> $name : FAIL (probe exit=$rc)"
    record "$name" FAIL "probe exit=$rc"
    continue
  fi
  # 期望状态不符视为 FAIL（如 rust-vs-gpui 应为 UNSUPPORTED 而非 PASS，防止偷偷伪造 L3）
  if [ "$status" != "$expect" ]; then
    echo ">>> $name : FAIL (status=$status want=$expect)"
    record "$name" FAIL "status=$status want=$expect"
    continue
  fi
  # 解析四级状态显示
  python3 - "$result" <<'PY'
import json,sys
d=json.load(open(sys.argv[1]))
rep=d.get('report') or {}
print("  L1/L2/L3/L4:", {l['level'].split('_')[0]:l['status'] for l in rep.get('levels',[])})
print("  summary:", rep.get('summary',''))
PY
  case "$status" in
    UNSUPPORTED) echo ">>> $name : UNSUPPORTED (诚实声明，非 Pass)"; record "$name" UNSUPPORTED "L3 无回读" ;;
    PASS) echo ">>> $name : PASS"; record "$name" PASS "" ;;
    *) echo ">>> $name : $status"; record "$name" "$status" "" ;;
  esac
done < <(printf '%s\n' "$CASES" | grep -v '^$')

echo ""
echo "============ 汇总 ============"
echo "PASS=$PASS FAIL=$FAIL SKIP=$SKIP UNSUPPORTED=$UNSUPPORTED NOT_RUN=$NOT_RUN"
[ -n "$FAILED" ] && echo "失败:$FAILED"

if [ -n "${GOX_REPORT_JSON:-}" ]; then
  python3 - "$GOX_REPORT_JSON" "$REPORT_LINES" <<'PY'
import json,sys
out=sys.argv[1]; lines=[l for l in sys.argv[2].split('\\n') if l.strip()]
cases=[]
for l in lines:
    p=l.split('|',2)
    cases.append({"case":p[0],"status":p[1],"reason":p[2] if len(p)>2 else ""})
report={"summary":{"PASS":0,"FAIL":0,"SKIP":0,"UNSUPPORTED":0,"NOT_RUN":0},"cases":cases}
for c in cases:
    report["summary"][c["status"]]=report["summary"].get(c["status"],0)+1
json.dump(report,open(out,"w"),ensure_ascii=False,indent=2)
print("结构化报告:",out)
PY
fi

# 任一 FAIL 返回 1；UNSUPPORTED/SKIP 不算失败也不冒充成功。
[ "$FAIL" -gt 0 ] && exit 1
exit 0

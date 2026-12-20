#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
kit=$(pwd -P)
d=$(mktemp -d "${TMPDIR:-/tmp}/starlink-test.XXXXXXXX")
trap 'rm -rf "$d"' EXIT
export HOME="$d/本地 用户"
export XDG_CONFIG_HOME="$HOME/.config"
mkdir -p "$d/业务 项目" "$HOME"
cp -R "$kit" "$d/发行 包"
cd "$d/业务 项目"
install="$d/发行 包/一键安装.command"
oc="$XDG_CONFIG_HOME/opencode"
tool="$XDG_CONFIG_HOME/aih/starlink/starlink"
run_setup() { /bin/sh "$install" "$@"; }
run_setup preview >/dev/null
test ! -d "$XDG_CONFIG_HOME"
mkdir -p "$oc"
echo personal >"$oc/AGENTS.md"
echo '{"theme":"original"}' >"$oc/tui.json"
run_setup
test ! -f AGENTS.md && test ! -d .harness
grep -q original "$oc/tui.json"
grep -q personal "$oc/AGENTS.md"
run_setup check
run_setup | grep -q '无需改动'
echo '通过  仅预览、安装、自检、幂等、保留配置'
"$tool" mine >"$d/result"
test "$(grep -c '^[1-5][.]' "$d/result")" = 5
test "$(grep -c 'SAT-M101' "$d/result")" = 1
if grep -qE 'SAT-M107|SAT-M108|旧摘要|IllegalArgumentException' "$d/result"; then exit 1; fi
"$tool" version >"$d/result"
test "$(grep -c '^[1-5][.]' "$d/result")" = 4
if grep -q SAT-M104 "$d/result"; then exit 1; fi
"$tool" start 1 >"$d/result"
grep -q '允许编码 否' "$d/result"
if "$tool" start SAT-M107 >/dev/null 2>&1; then exit 1; fi
if "$tool" start '../越界' >/dev/null 2>&1; then exit 1; fi
if "$tool" show 5 version >/dev/null 2>&1; then exit 1; fi
test ! -d .harness
echo '通过  列表去重、过滤、按版本查看、模拟任务保护'
run_setup demo
cd "$d/order-practice"
"$tool" locate | grep -q demo-order-query
"$tool" context quick src/main/java/demo/OrderQuery.java >"$d/result"
grep -q '编译目标 8' "$d/result"
grep -q 'OrderQueryTest.java' "$d/result"
"$tool" context complex |grep -q '独立复核'
code=0
"$tool" reports . >"$d/result" || code=$?
test "$code" = 3
grep -q '未验证通过' "$d/result"
echo '通过  编译目标、相邻测试、复杂任务和无报告保护'
"$tool" start 1 >"$d/result"
grep -q '允许编码 是' "$d/result"
grep -q 'OrderQuery.list' "$d/result"
"$tool" note SAT-M101 '下一步补空值断言'
"$tool" resume >"$d/result"
grep -q '下一步补空值断言' "$d/result"
"$tool" start 4 version >"$d/result"
grep -q '跨仓演示' "$d/result"
if "$tool" done SAT-M102 >/dev/null 2>&1; then exit 1; fi
mkdir -p .git
echo 'ref: refs/heads/test-one' >.git/HEAD
"$tool" home >"$d/result"
if grep -q '空值断言' "$d/result"; then exit 1; fi
grep -q test-one "$d/result"
rm -f .git/HEAD
"$tool" done SAT-M101
if "$tool" resume >"$d/result" 2>&1; then exit 1; fi
echo '不覆盖已有练习' >>任务.md
run_setup demo >/dev/null
grep -q '不覆盖已有练习' 任务.md
echo '通过  练习、跨仓预览、按分支续办、完成、重复体验'
cd "$kit/测试/项目任务样例"
"$tool" home >"$d/result"
grep -q '项目任务' "$d/result"
if grep -qE 'SAT-M101|order-fix|order-batch' "$d/result"; then exit 1; fi
"$tool" kit |grep -q 'order-fix'
"$tool" kit order-fix |grep -q '根因、回归'
"$tool" kit order-batch |grep -q '独立复核'
if "$tool" kit ../bad >/dev/null 2>&1; then exit 1; fi
echo '通过  项目任务隔离、缺陷证据、独立复核和编号限制'
run_setup rollback
test ! -f "$tool" && test ! -f "$oc/commands/starlink.md"
grep -q original "$oc/tui.json"
echo '保留同名私有命令' >"$oc/commands/starlink.md"
if run_setup >/dev/null 2>&1; then exit 1; fi
grep -q '私有命令' "$oc/commands/starlink.md"
test ! -f "$tool"
echo '通过  回退和冲突保护'

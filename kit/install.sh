#!/bin/sh
# 双击安装。预检所有目标，通过后才改文件。只接管清单中列出的路径。
set -eu
PATH=/usr/bin:/bin:/usr/sbin:/sbin
export PATH
umask 077
cd "$(dirname "$0")"
kit=$(pwd -P)
mode=${1:-install}
cfg=${XDG_CONFIG_HOME:-"$HOME/.config"}
cfg=${cfg%/}
[ -n "$cfg" ] || exit 2
tab=$(printf '\t')
record=aih/starlink-files.tsv
back=aih/starlink-backups
msg() { printf '%s\n' "$*"; }
die() { msg "$*" >&2; exit 2; }
case "$cfg" in /*) ;; *) die '配置根须为绝对路径。';; esac
case "$mode" in install|demo|check|preview|rollback) :;; *) die '可选参数  check / preview / rollback / demo';; esac
sha() {
    if command -v sha256sum >/dev/null 2>&1; then sha256sum <"$1" | awk '{print $1}'
    else shasum -a 256 <"$1" | awk '{print $1}'; fi
}
guard() {
    case "$1" in aih/starlink/*|opencode/skills/corp-change/*|opencode/commands/starlink.md|opencode/starlink-workbench/*|opencode/plugins/starlink-workbench/*|opencode/tui.json|aih/starlink-files.tsv) :;; *) die "未受管路径 $1";; esac
    case "/$1/" in */../*|*/./*|*//*|*\\*) die '目录无效。';; esac
    part="$cfg/$1"
    while [ "$part" != "$cfg" ]; do
        [ "$part" != / ] || die "配置路径不规范。"
        [ ! -L "$part" ] || die "保留链接 $part"
        part=$(dirname "$part")
    done
    if [ -e "$cfg/$1" ] && [ ! -f "$cfg/$1" ]; then die "保留已有目录 $1"; fi
}
copy_one() {
    dest="$cfg/$2"
    parent=$(dirname "$dest")
    mkdir -p "$parent"
    new=$(mktemp "$parent/.starlink.XXXXXXXX")
    cp "$1" "$new"
    case "$2" in aih/starlink/starlink|aih/starlink/native/*) chmod 700 "$new";; esac
    mv -f "$new" "$dest"
}
restore() {
    while IFS="$tab" read -r hash rel; do
        guard "$rel"
        if [ -f "$1/before/$rel" ]; then copy_one "$1/before/$rel" "$rel"
        else rm -f "$cfg/$rel"; fi
    done < "$1/changes"
}
[ ! -L "$cfg" ] && [ ! -L "$cfg/aih" ] && [ ! -L "$cfg/$back" ] && [ ! -L "$cfg/$record" ] || die '配置目录或清单含链接，保留原状。'
if [ "$mode" = check ]; then
    [ -s "$cfg/$record" ] || die '请先安装。'
    while IFS="$tab" read -r hash rel; do
        guard "$rel"
        [ -f "$cfg/$rel" ] && [ "$(sha "$cfg/$rel")" = "$hash" ] || die "缺失或手改 $rel"
    done <"$cfg/$record"
    msg 'Starlink 本机文件自检通过。'
    exit 0
fi
demo=$(dirname "$(dirname "$kit")")/order-practice
if [ "$mode" = demo ] && { [ -e "$demo" ] || [ -L "$demo" ]; }; then
    [ ! -L "$demo" ] && [ -f "$demo/.aih-practice" ] && [ "$(cat "$demo/.aih-practice")" = order-query-v1 ] || die "已有同名目录，未改动 $demo"
fi
tmp=$(mktemp -d "${TMPDIR:-/tmp}/starlink.XXXXXXXX")
writing=no
locked=no
finish() {
    if [ "$writing" = yes ]; then restore "$snap" || :; fi
    if [ "$locked" = yes ]; then rmdir "$cfg/aih/.starlink-install.lock" 2>/dev/null || :; fi
    rm -rf "$tmp"
}
trap finish EXIT
trap 'exit 2' INT TERM HUP
if [ "$mode" != preview ]; then
    mkdir -p "$cfg/aih"
    mkdir "$cfg/aih/.starlink-install.lock" 2>/dev/null || die '已有安装在运行，未写入。'
    locked=yes
fi
if [ "$mode" = rollback ]; then
    [ -f "$cfg/$back/latest" ] || die '暂无快照。'
    key=$(cat "$cfg/$back/latest")
    case "$key" in ''|*[!A-Za-z0-9._-]*|.*) die '快照无效。';; esac
    snap="$cfg/$back/$key"
    [ ! -L "$snap" ] && [ -f "$snap/changes" ] || die '快照无效。'
    while IFS="$tab" read -r hash rel; do
        guard "$rel"
        [ -f "$cfg/$rel" ] && [ "$(sha "$cfg/$rel")" = "$hash" ] || die "升级后有手改，停止回退 $rel"
    done <"$snap/changes"
    restore "$snap"
    if [ -f "$snap/previous" ]; then cp "$snap/previous" "$cfg/$back/latest"; else rm -f "$cfg/$back/latest"; fi
    msg '已回退上次安装，保留资料、进度和练习。'
    exit 0
fi
: >"$tmp/changes"
: >"$tmp/list"
: >"$tmp/known"
if [ -f "$cfg/$record" ]; then cat "$cfg/$record" >>"$tmp/known"; fi
cat legacy.tsv >>"$tmp/known"
case "$(uname -s)" in Darwin) platform=darwin;; Linux) platform=linux;; *) platform=other;; esac
case "$(uname -m)" in x86_64|amd64) arch=amd64;; arm64|aarch64) arch=arm64;; *) arch=other;; esac
while IFS="$tab" read -r hash rel; do
    case "$rel" in
        "aih/starlink/native/$platform-$arch") :;;
        aih/starlink/native/*) continue;;
    esac
    guard "$rel"
    [ -f "payload/$rel" ] && [ ! -L "payload/$rel" ] && [ "$(sha "payload/$rel")" = "$hash" ] || die "安装包不完整 $rel"
    # 用户自己的 TUI 配置始终优先，不处理 JSONC 或已有内容。
    if [ "$rel" = opencode/tui.json ]; then
        if [ -e "$cfg/opencode/tui.jsonc" ] || { [ -e "$cfg/$rel" ] && ! grep -Fqx "$hash$tab$rel" "$tmp/known"; }; then
            msg '已保留原 TUI 设置。若 1.x 首页未出现，请用 /starlink 我的任务。'; continue
        fi
    fi
    printf '%s\t%s\n' "$hash" "$rel" >>"$tmp/list"
    if [ -f "$cfg/$rel" ]; then
        was=$(sha "$cfg/$rel")
        if [ "$hash" = "$was" ]; then continue; fi
        grep -Fqx "$was$tab$rel" "$tmp/known" || die "同名文件有手改，保留原文件 $rel"
    fi
    printf '%s\t%s\n' "$hash" "$rel" >>"$tmp/changes"
done <manifest.tsv
if ! cmp -s "$tmp/list" "$cfg/$record"; then printf '%s\t%s\n' "$(sha "$tmp/list")" "$record" >>"$tmp/changes"; fi
if [ "$mode" = preview ]; then cut -f2 "$tmp/changes"; msg '仅预览，未改动。'; exit 0; fi
if [ -s "$tmp/changes" ]; then
    mkdir -p "$cfg/$back"
    snap=$(mktemp -d "$cfg/$back/v1.4.XXXXXXXX")
    if [ -f "$cfg/$back/latest" ]; then cp "$cfg/$back/latest" "$snap/previous"; fi
    cp "$tmp/changes" "$snap/changes"
    while IFS="$tab" read -r hash rel; do
        if [ -f "$cfg/$rel" ]; then
            mkdir -p "$snap/before/$(dirname "$rel")"
            cp "$cfg/$rel" "$snap/before/$rel"
        fi
    done <"$tmp/changes"
    writing=yes
    while IFS="$tab" read -r hash rel; do
        src="payload/$rel"
        if [ "$rel" = "$record" ]; then src="$tmp/list"; fi
        copy_one "$src" "$rel"
    done <"$tmp/changes"
    basename "$snap" >"$snap/new"
    mv -f "$snap/new" "$cfg/$back/latest"
    writing=no
    msg 'Starlink DevKit 1.4 已安装。'
else
    msg '已是当前版本，无需改动。'
fi
if [ "$mode" = demo ]; then
    if [ ! -d "$demo" ]; then
        mkdir "$demo"
        cp -R "$kit/../测试/编码练习/初始项目/." "$demo/"
        echo order-query-v1 >"$demo/.aih-practice"
    fi
    msg "练习目录 $demo"
    msg '进入 OpenCode 后输入 /starlink 开始第一个任务'
else
    msg '重启 OpenCode，用 /starlink 我的任务 或直接输入 /starlink 加开发需求。'
fi

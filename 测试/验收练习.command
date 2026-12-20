#!/bin/sh
# 只在确认过练习改动后运行，会执行练习内的 Java 代码。
set -eu
cd "$(dirname "$0")"
here=$(pwd -P)
cd ../../order-practice || exit 2
[ -f .aih-practice ] && [ "$(cat .aih-practice)" = order-query-v1 ] || { echo '仅用于独立练习。'; exit 2; }
if ! command -v javac >/dev/null || ! command -v java >/dev/null; then
    echo '运行 Java 验收需要项目已有的 JDK。安装与任务列表不依赖它。'; exit 2
fi
dest=$(mktemp -d "${TMPDIR:-/tmp}/starlink-java.XXXXXXXX")
trap 'rm -rf "$dest"' EXIT
javac -encoding UTF-8 -proc:none -d "$dest" src/main/java/demo/Order.java src/main/java/demo/OrderStatus.java src/main/java/demo/OrderQuery.java src/test/java/demo/OrderQueryTest.java "$here/编码练习/外部验收/Acceptance.java"
java -cp "$dest" demo.OrderQueryTest
java -cp "$dest" check.Acceptance
echo '项目测试及 8 组独立验收均已通过。'

#!/bin/sh
set -eu
cd "$(dirname "$0")"
/bin/sh kit/install.sh demo
cd ../order-practice
if command -v opencode >/dev/null 2>&1; then exec opencode; fi
printf '请在 OpenCode 中打开 %s\n' "$(pwd -P)"

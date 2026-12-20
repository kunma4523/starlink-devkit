#!/bin/sh
# 发布机上构建可复现的离线程序。只使用 Go 标准库。
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off
out=../../kit/payload/aih/starlink/native
mkdir -p "$out"
for os in linux darwin windows; do
 for cpu in amd64 arm64; do
    ext=
    if [ "$os" = windows ];then ext=.exe;fi
    GOOS="$os" GOARCH="$cpu" go build -buildvcs=false -trimpath -ldflags="-s -w -buildid=" -o "$out/$os-$cpu$ext" .
 done
done
cp "$(go env GOROOT)/LICENSE" ../../kit/payload/aih/starlink/Go.LICENSE

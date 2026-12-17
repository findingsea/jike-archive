#!/bin/sh
# Resolve the packaged tool relative to this skill, not the caller's project.
set -eu
skill=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
if [ -n "${JIKE_ARCHIVE_BIN:-}" ]; then
  bin=$JIKE_ARCHIVE_BIN
elif [ -x "$skill/bin/jike-archive" ]; then
  bin=$skill/bin/jike-archive
elif command -v jike-archive >/dev/null 2>&1; then
  bin=$(command -v jike-archive)
elif [ -f "$skill/../../../go.mod" ] && [ -x "$skill/../../../jike-archive-macos" ]; then
  bin=$skill/../../../jike-archive-macos
else
  printf '%s\n' '未找到 jike-archive。请安装与本机平台匹配的年鉴发行包，或在源码仓库运行 make build。' >&2
  exit 1
fi
exec "$bin" yearbook export "$@"

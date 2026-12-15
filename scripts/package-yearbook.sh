#!/bin/sh
# Usage: sh scripts/package-yearbook.sh [release-dir]; GOOS/GOARCH optional.
# A release contains an allowlist only. Never copy the source tree or runtime data.
set -eu
umask 077
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd -P)
out=${1:-"$root/dist"}
mkdir -p "$out"; out=$(CDPATH= cd -- "$out" && pwd -P)
os=${GOOS:-$(go env GOOS)}; arch=${GOARCH:-$(go env GOARCH)}
case "$os" in darwin|linux) ;; *) echo 'This installer supports macOS and Linux.' >&2; exit 2;; esac
name=jike-yearbook-$os-$arch
stage=$(mktemp -d "${TMPDIR:-/tmp}/jike-release.XXXXXXXX")
cleanup(){ case "$stage" in "${TMPDIR:-/tmp}"/jike-release.????????) [ -d "$stage" ] && rm -rf -- "$stage";; esac; }; trap cleanup EXIT
mkdir -p "$stage/$name/skill/bin"
# No account data, previews, caches, or local configuration in a distributable.
export COPYFILE_DISABLE=1
(cd "$root" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -o "$stage/$name/skill/bin/jike-archive" .)
cp "$root/.agents/skills/jike-yearbook/SKILL.md" "$root/.agents/skills/jike-yearbook/export.sh" "$root/.agents/skills/jike-yearbook/run.cjs" "$stage/$name/skill/"
cp "$root/scripts/install-yearbook.sh" "$stage/$name/install.sh"
cp "$root/docs/yearbook-standalone.md" "$stage/$name/README.md"
chmod 755 "$stage/$name/skill/bin/jike-archive" "$stage/$name/skill/export.sh" "$stage/$name/install.sh"
(cd "$stage" && tar -czf "$name.tar.gz" "$name")
# Explicit invocation rebuilds the platform's release artifact atomically.
cp "$stage/$name.tar.gz" "$out/$name.tar.gz.tmp.$$" && mv "$out/$name.tar.gz.tmp.$$" "$out/$name.tar.gz"
printf '%s\n' "$out/$name.tar.gz"

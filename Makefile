# 即刻档案 (jike-archive) 构建脚本
#
# 说明：
# - `-u GOROOT`：清掉 shell 残留的旧版 GOROOT（如指向 go@1.22），让 go 自动推断正确版本。
#   在自己已 source 过 .zshrc 的终端里这行无害；在残留旧 GOROOT 的环境里则是必需的。
# - `GOCACHE` / `GOMODCACHE` 指向 /tmp：绕过文件沙箱对 ~/go/pkg/mod 和
#   ~/Library/Caches/go-build 的写入限制。在自己正常终端里可删掉这两项。

GO_ENV := env -u GOROOT GOCACHE=/tmp/go-cache GOMODCACHE=/tmp/go-mod-cache

.DEFAULT_GOAL := build
.PHONY: build test vet run clean yearbook-release yearbook-skill

# Agent-neutral distribution with native engines for both Mac and Windows.
yearbook-skill:
	$(GO_ENV) python3 scripts/package-agent-skill.py

yearbook-release:
	$(GO_ENV) sh scripts/package-yearbook.sh

build:
	$(GO_ENV) go build -o jike-archive-macos .

test:
	$(GO_ENV) go test ./...

vet:
	$(GO_ENV) go vet ./...

run: build
	./jike-archive-macos

clean:
	rm -f jike-archive-macos

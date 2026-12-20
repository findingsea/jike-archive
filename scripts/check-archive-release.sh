#!/bin/sh
# Reproducible smoke test against the packaged binary, never the user's archive.
# KEEP the temp root printed below for inspection. No user-level installation.
set -eu
umask 077
pkg=${1:?provide a release tarball}; pkg=$(CDPATH= cd -- "$(dirname -- "$pkg")" && pwd -P)/$(basename -- "$pkg")
tmp=$(mktemp -d "${TMPDIR:-/tmp}/yearbook-check.XXXXXXXX"); printf 'Fixture workspace: %s\n' "$tmp"
tar -xzf "$pkg" -C "$tmp"; mkdir "$tmp/unrelated project" "$tmp/input archive"
cd "$tmp/unrelated project"
sh "$tmp"/jike-archive-*/install.sh "$tmp/skills" "$tmp/bin"
cli=$tmp/bin/jike-archive; skill=$tmp/skills/jike-archive/run.cjs
printf '%s\n' '{"profile":{"username":"fixture-user","screenName":"合成测试"},"posts":[{"id":"one","type":"ORIGINAL_POST","content":"一本《三体》","createdAt":"2025-02-01T12:00:00+08:00","topic":{"content":"读书会"},"likeCount":3}],"source":"import","schemaVersion":2}' > "$tmp/input archive/dataset.json"
input="$tmp/input archive/dataset.json"; before=$(cksum < "$input")
# If export touched the store or inferred it from cwd, these checks fail.
node "$skill" yearbook --input "$input" --year 2025 --tz Asia/Shanghai --offline --no-browser --out 'input result'
"$cli" yearbook export --source archive --data-dir "$tmp/input archive" --year 2025 --tz Asia/Shanghai --offline --no-browser --out 'archive result'
[ "$(cksum < "$input")" = "$before" ]
if "$cli" yearbook export --demo --out 'input result' --no-browser >/dev/null 2>&1; then echo 'Overwrote an existing output' >&2; exit 1; fi
if "$cli" yearbook export --demo --input "$input" --out mixed --no-browser >/dev/null 2>&1; then echo 'Mixed demo and backup accepted' >&2; exit 1; fi
if "$cli" yearbook export --input "$input" --year 2021 --out missing --no-browser >/dev/null 2>&1; then echo 'Absent year not reported' >&2; exit 1; fi
node <<'JS'
const fs=require('node:fs'),assert=require('node:assert/strict');
for(const dir of ['input result','archive result']){const list=fs.readdirSync(dir);assert(list.includes('manifest.json'));assert(list.some(f=>f.endsWith('.svg')));assert(list.some(f=>f.endsWith('.md')));assert(!list.some(f=>f.endsWith('.png')));const m=JSON.parse(fs.readFileSync(dir+'/manifest.json'));assert.equal(m.year,2025);assert.equal(m.status,'partial')}
for(const ext of ['md','svg']){const read=dir=>fs.readFileSync(dir+'/'+fs.readdirSync(dir).find(f=>f.endsWith('.'+ext)),'utf8');assert.equal(read('input result'),read('archive result'))}console.log('Partial exports match; offline backup preserved.');
JS
# Full is opt-in because it requires a real, usable Chromium installation.
if [ "${YEARBOOK_CHECK_FULL:-0}" = 1 ]; then
 node "$skill" yearbook --demo --year 2025 --offline --out 'demo result'
 node "$skill" yearbook --input "$input" --year 2025 --tz Asia/Shanghai --offline --out 'backup result'
 [ "$(cksum < "$input")" = "$before" ]
 node <<'JS'
const fs=require('node:fs'),assert=require('node:assert/strict');
for(const d of ['demo result','backup result']){const m=JSON.parse(fs.readFileSync(d+'/manifest.json'));assert.equal(m.status,d==='demo result'?'complete':'partial',JSON.stringify(m.warnings));if(d==='backup result')assert(m.warnings.some(w=>w.includes('互动明细未齐')));const paths=fs.readdirSync(d,{recursive:true}).filter(f=>f.endsWith('.png'));assert.equal(paths.length,10);assert(paths.includes("即刻年鉴-2025-长图.png"));for(const f of paths){const p=fs.readFileSync(d+'/'+f);assert.equal(p.readUInt32BE(16),1080);assert.equal(p.readUInt32BE(20),f.endsWith("-长图.png")?10160:1440)}}console.log('Standalone demo and backup nine-PNG exports passed.');
JS
fi

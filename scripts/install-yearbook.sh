#!/bin/sh
# From an extracted release: sh install.sh [skill-root [bin-dir]]
set -eu
umask 077
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
skills=${1:-"${DSH_HOME:-$HOME/.dsh}/skills"}; bins=${2:-"$HOME/.local/bin"}
[ "$#" -le 2 ] && [ -f "$here/skill/SKILL.md" ] && [ -x "$here/skill/bin/jike-archive" ] || { echo 'Run install.sh from a packaged release.' >&2; exit 2; }
command -v node >/dev/null 2>&1 || { echo 'Install Node.js 20 or later first.' >&2; exit 1; }
node -e 'process.exit(+process.versions.node.split(".")[0]>=20?0:1)' || { echo 'Node.js 20+ required.' >&2; exit 1; }
"$here/skill/bin/jike-archive" yearbook export --help >/dev/null 2>&1 || { echo 'Binary cannot run on this platform.' >&2; exit 1; }
mkdir -p "$skills" "$bins"
skills=$(CDPATH= cd -- "$skills" && pwd -P); bins=$(CDPATH= cd -- "$bins" && pwd -P)
dest=$skills/jike-yearbook; command_path=$bins/jike-archive
for path in "$dest" "$command_path"; do [ ! -e "$path" ] && [ ! -L "$path" ] || { printf 'Already exists; nothing replaced: %s\n' "$path" >&2; exit 1; }; done
mkdir "$dest" && mkdir "$dest/bin"
install -m 755 "$here/skill/bin/jike-archive" "$dest/bin/jike-archive"
install -m 644 "$here/skill/SKILL.md" "$dest/SKILL.md"
install -m 644 "$here/skill/run.cjs" "$dest/run.cjs"
install -m 755 "$here/skill/export.sh" "$dest/export.sh"
ln -s "$dest/bin/jike-archive" "$command_path"
printf 'Skill: %s\nCLI:   %s\n' "$dest" "$command_path"

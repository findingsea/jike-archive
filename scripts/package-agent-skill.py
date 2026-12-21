#!/usr/bin/env python3
"""Build a single allowlisted, offline-installable Skill ZIP for native macOS, Windows and Linux."""
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / '.agents/skills/jike-archive'
TARGETS = [('darwin', 'arm64'), ('darwin', 'amd64'), ('windows', 'amd64'), ('windows', 'arm64'), ('linux', 'amd64'), ('linux', 'arm64')]


def go(*args, **env):
    return subprocess.check_output(['go', *args], cwd=ROOT, env={**os.environ, **env})


def package():
    dist = ROOT / 'dist'
    dist.mkdir(exist_ok=True)
    data = {name: (SKILL / name).read_bytes() for name in ('SKILL.md', 'run.cjs')}
    goroot = Path(go('env', 'GOROOT').decode().strip())
    license_path = goroot / 'LICENSE'
    if not license_path.exists() and goroot.name == 'libexec':  # Homebrew layout
        license_path = goroot.parent / 'LICENSE'
    data['licenses/Go.txt'] = license_path.read_bytes()
    qr = go('list', '-m', '-f', '{{.Dir}}', 'github.com/skip2/go-qrcode').decode().strip()
    data['licenses/go-qrcode.txt'] = (Path(qr) / 'LICENSE').read_bytes()
    hashes = {}
    with tempfile.TemporaryDirectory(dir=dist, prefix='.skill-build-') as tmp:
        for system, arch in TARGETS:
            key = f'{system}-{arch}'
            name = 'jike-archive' + ('.exe' if system == 'windows' else '')
            binary = Path(tmp) / key / name
            binary.parent.mkdir()
            go('build', '-trimpath', '-buildvcs=false', '-ldflags=-s -w', '-o', str(binary), '.',
               GOOS=system, GOARCH=arch, CGO_ENABLED='0')
            payload = binary.read_bytes()
            hashes[key] = hashlib.sha256(payload).hexdigest()
            data[f'bin/{key}/{name}'] = payload
            print('Built', key, flush=True)
        data['engines.json'] = (json.dumps({'schema': 1, 'sha256': hashes}, indent=2) + '\n').encode()
        archive = Path(tmp) / 'jike-archive.zip'
        with zipfile.ZipFile(archive, 'w', compression=zipfile.ZIP_DEFLATED) as z:
            for name, payload in sorted(data.items()):
                item = zipfile.ZipInfo(name, date_time=(2024, 1, 1, 0, 0, 0))
                item.create_system = 3
                item.external_attr = (0o100755 if name.startswith('bin/') else 0o100644) << 16
                z.writestr(item, payload, compress_type=zipfile.ZIP_DEFLATED)
        zipped = archive.read_bytes()
        with zipfile.ZipFile(io.BytesIO(zipped)) as z:
            assert z.testzip() is None and set(z.namelist()) == set(data)
        checksum = hashlib.sha256(zipped).hexdigest()
        dest = dist / archive.name
        archive.replace(dest)
        sums = Path(tmp) / 'jike-archive.zip.sha256'
        sums.write_text(f'{checksum}  {archive.name}\n', encoding='ascii')
        sums.replace(dist / sums.name)
        print(f'{dest}\nSHA-256 {checksum}')


if __name__ == '__main__':
    package()

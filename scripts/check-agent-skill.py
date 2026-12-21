#!/usr/bin/env python3
"""Offline release acceptance. Fixtures only; never install to a real Agent profile."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess
import tempfile
from zipfile import ZipFile


def check(pkg, full):
    mac = {'darwin-amd64': 0x01000007, 'darwin-arm64': 0x0100000C}
    linux = {'linux-amd64': 62, 'linux-arm64': 183}
    win = {'windows-amd64': 0x8664, 'windows-arm64': 0xAA64}
    with tempfile.TemporaryDirectory(prefix='archive-skill-') as td:
        base = Path(td)
        skill = base / '技能 目录' / 'jike-archive'
        cwd = base / '不相关的 工作区'
        cwd.mkdir()
        with ZipFile(pkg) as z:
            names = {'SKILL.md', 'run.cjs', 'engines.json', 'licenses/Go.txt', 'licenses/go-qrcode.txt'}
            paths = {k: f'bin/{k}/jike-archive' + ('.exe' if k in win else '') for k in (*mac, *win, *linux)}
            assert sorted(z.namelist()) == sorted(names | set(paths.values())), 'unexpected release file'
            meta = json.loads(z.read('engines.json'))
            assert meta['schema'] == 1 and set(meta['sha256']) == set(paths)
            for k, name in paths.items():
                b = z.read(name)
                assert hashlib.sha256(b).hexdigest() == meta['sha256'][k]
                if k in win:
                    offset = struct.unpack_from('<I', b, 0x3C)[0]
                    assert b[:2] == b'MZ' and b[offset:offset+4] == b'PE\0\0' and struct.unpack_from('<H', b, offset+4)[0] == win[k]
                elif k in linux:
                    assert b[:6] == b'\x7fELF\x02\x01' and struct.unpack_from('<H', b, 18)[0] == linux[k]
                else:
                    assert struct.unpack_from('<II', b) == (0xfeedfacf, mac[k])
                assert (z.getinfo(name).external_attr >> 16) & 0o111
            z.extractall(skill)  # Python's extractall does not restore POSIX mode bits.
            if os.name != 'nt':
                for name in paths.values():
                    (skill / name).chmod(0o755)
        def run(*args, ok=True):
            p = subprocess.run(['node', str(skill / 'run.cjs'), *map(str,args)], cwd=cwd,
                               capture_output=True, timeout=120)
            assert (p.returncode == 0) == ok, p.stderr.decode('utf-8', errors='replace')
            return p.stdout
        assert json.loads(run('--doctor'))['engine'] == 'ready'
        body = json.dumps({'profile': {'username': 'fixture-user', 'screenName': '示例'}, 'source':'import',
                           'posts':[{'id':'1','type':'ORIGINAL_POST','createdAt':'2025-02-01T12:00:00+08:00','content':'合成示例'}]}, ensure_ascii=False).encode()
        backup = cwd / '本人 合成备份.json'
        backup.write_bytes(body)
        root = cwd / '档案目录'
        assert not json.loads(run('status','--data-dir',root))['hasArchive'] and not root.exists()
        root.mkdir()
        (root/'dataset.json').write_bytes(body)
        assert json.loads(run('status','--data-dir',root))['posts'] == 1
        for args in [('--input',backup),('--data-dir',root)]:
            a = json.loads(run('analyze',*args))
            assert a['postCount'] == 1 and not a['profile']['username'] and 'posts' not in a
        restored = cwd / '新备份.json'
        run('backup','--data-dir',root,'--out',restored)
        run('backup','--data-dir',root,'--out',restored,ok=False)
        assert restored.read_bytes() == body
        for src, args in [('备份', ['--input', backup]), ('样例', ['--demo'])]:
            out = cwd / f'{src} 年鉴'
            run('yearbook', *args, '--year', '2025', '--offline', '--out', out, *([] if full else ['--no-browser']))
            m = json.loads((out/'manifest.json').read_text(encoding='utf-8'))
            assert m['status'] == ('complete' if full else 'partial'), m['warnings']
            assert set(m['files']) == {p.name for p in out.iterdir()} and len(m['files']) == (14 if full else 3)
            assert m['year'] == 2025 and len(list(out.glob('*.md'))) == len(list(out.glob('*.svg'))) == 1
            if full:
                long = out/'即刻年鉴-2025-长图.png'
                assert struct.unpack_from('>II', long.read_bytes(), 16) == (1080,10160)
                cards = [f for f in out.glob('*.png') if f != long]
                assert len(cards) == 9
                for f in cards:
                    assert struct.unpack_from('>II', f.read_bytes(), 16) == (1080,1440)
                with ZipFile(next(out.glob('*.zip'))) as inner:
                    assert inner.testzip() is None and len(inner.namelist()) == 10
            run(*args, '--offline', '--out', out, ok=False)
        assert backup.read_bytes() == body
        print('PASS: six native headers, hashes, isolated launcher, demo and backup exports, refusal to overwrite; status:', m['status'])


if __name__ == '__main__':
    p = argparse.ArgumentParser(); p.add_argument('package', type=Path); p.add_argument('--full', action='store_true')
    a = p.parse_args(); check(a.package, a.full)

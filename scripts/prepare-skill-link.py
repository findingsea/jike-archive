#!/usr/bin/env python3
"""Prepare an isolated engine snapshot and pin it in the GitHub skill. Never push."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / '.agents/skills/jike-archive'


def prepare(package):
    subprocess.run([sys.executable, ROOT / 'scripts/check-agent-skill.py', package], check=True)
    with tempfile.TemporaryDirectory() as temp, ZipFile(package) as z:
        env = dict(os.environ, GIT_INDEX_FILE=str(Path(temp) / 'index'))

        def git(*args, data=None):
            return subprocess.check_output(['git', *args], cwd=ROOT, env=env, input=data).decode().strip()

        # A separate index excludes working files, local profiles and staging changes.
        git('read-tree', '--empty')
        hashes = json.loads(z.read('engines.json'))['sha256']
        for name in sorted(z.namelist()):
            if not name.startswith(('bin/', 'licenses/')):
                continue
            payload = z.read(name)
            if name.startswith('bin/'):
                key = name.split('/')[1]
                if hashlib.sha256(payload).hexdigest() != hashes[key]:
                    raise ValueError('Engine digest mismatch: ' + key)
            obj = git('hash-object', '-w', '--stdin', data=payload)
            git('update-index', '--add', '--cacheinfo', '100644', obj, name)
        tree = git('write-tree')
        branch = 'codex/engines-' + tree[:12]
        ref = 'refs/heads/' + branch
        if git('branch', '--list', branch):
            rev = git('rev-parse', ref)
            if git('rev-parse', rev + '^{tree}') != tree:
                raise ValueError('Local engine branch has changed')
        else:
            rev = git('commit-tree', tree, '-m', 'build: publish verified Jike Archive engines and licenses')
            git('update-ref', ref, rev, '')
        manifest = {'revision': rev, 'sha256': hashes}
        (SKILL / 'download.json').write_text(json.dumps(manifest, indent=2) + '\n', encoding='utf-8')
        print('Local engine snapshot:', branch, rev)
        print('Publish the engine branch before distributing the updated skill.')


if __name__ == '__main__':
    prepare(Path(sys.argv[1]) if len(sys.argv) > 1 else ROOT / 'dist/jike-archive.zip')

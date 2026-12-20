'use strict';
// Portable Agent entry point: no shell, package manager, network installer or cwd assumption.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const {spawnSync} = require('node:child_process');

function platformKey(os, arch) {
  const system = {darwin:'darwin', win32:'windows'}[os];
  const cpu = {x64:'amd64', arm64:'arm64'}[arch];
  return system && cpu ? `${system}-${cpu}` : null;
}
function resolveEngine(root, os = process.platform, arch = process.arch) {
  const key = platformKey(os, arch);
  const exe = os === 'win32' ? 'jike-archive.exe' : 'jike-archive';
  const index = path.join(root, 'engines.json');
  if (fs.existsSync(index)) {
    if (!key) throw Error('通用包仅支持 macOS / Windows 的 x64 或 ARM64 原生 Agent；WSL 或云端不是 Windows 本机。');
    const file = path.join(root, 'bin', key, exe);
    const expected = JSON.parse(fs.readFileSync(index, 'utf8')).sha256?.[key];
    if (!/^[a-f0-9]{64}$/.test(expected || '') || !fs.existsSync(file)) throw Error('运行包不完整，请重新取得完整 Skill 包，不要单独复制 SKILL.md。');
    if (crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex') !== expected) throw Error('程序校验失败，已停止；请核对发行包来源。');
    return file;
  }
  // Legacy single-platform packages, or development inside the actual repository only.
  const local = path.join(root, 'bin', exe);
  if (fs.existsSync(local)) return local;
  const repo = path.resolve(root, '../../..');
  if (fs.existsSync(path.join(repo, 'yearbook_cli.go'))) {
    const dev = process.env.JIKE_ARCHIVE_BIN || path.join(repo, os === 'win32' ? exe : 'jike-archive-macos');
    if (path.isAbsolute(dev) && fs.existsSync(dev)) return dev;
  }
  throw Error('找不到本机引擎。接收方请使用完整发行包；源码开发者请先构建当前平台程序。');
}
function main(args) {
  if (Number(process.versions.node.split('.')[0]) < 20) throw Error('需要本机 Node.js 20+；不会自动安装依赖。');
  const bin = resolveEngine(__dirname);
  const run = (a, stdio = 'inherit', extraEnv = {}) => {
    const p = spawnSync(bin, a, {stdio, shell:false, windowsHide:true, env:{...process.env, ...extraEnv, JIKE_YEARBOOK_NODE:process.execPath}});
    if (p.error) throw Error(`本机无法运行即刻档案：${p.error.code || p.error.message}。请检查解压权限和设备策略，不要关闭系统防护。`);
    if (p.status === null) throw Error(`运行中断：${p.signal || '未知原因'}`);
    return p.status;
  };
  if (args.length === 1 && args[0] === '--doctor') {
    const rc = run(['yearbook','export','--help'], 'ignore');
    console.log(JSON.stringify({platform:process.platform, arch:process.arch, node:process.versions.node, engine:rc === 0 ? 'ready' : 'failed', browser:'not-tested'}));
    return rc;
  }
  if (args[0] === '--help') {
    console.log('即刻档案 | open [--data-dir DIR] | status [--data-dir DIR] | analyze [--data-dir DIR | --input FILE | --demo] | backup --data-dir DIR --out FILE [--previous] | yearbook --help');
    return 0;
  }
  if (['status','analyze','backup'].includes(args[0])) return run(['archive',...args]);
  if (!args.length || args[0] === 'open') args = ['--open-archive',...args.slice(1)];
  if (args[0] === 'yearbook') args = args.slice(1);
  // Explicit user request only. The engine stays in the foreground, managed by the Agent.
  if (args.length === 1 && args[0] === '--open-archive') return run([]);
  if (args[0] === '--open-archive') {
    if (args.length !== 3 || args[1] !== '--data-dir' || !args[2].trim()) {
      throw Error('请指定 --open-archive --data-dir 档案目录');
    }
    return run([], 'inherit', {JIKE_DATA_DIR:path.resolve(args[2])});
  }
  return run(['yearbook','export','--require-current',...args]);
}
if (require.main === module) {
  try { process.exitCode = main(process.argv.slice(2)); }
  catch (e) { console.error(e.message); process.exitCode = 1; }
}
module.exports = {platformKey, resolveEngine};

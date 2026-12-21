'use strict';
// Portable Agent entry point: no shell, package manager or cwd assumption.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const {spawnSync} = require('node:child_process');

function platformKey(os, arch) {
  const system = {darwin:'darwin', win32:'windows', linux:'linux'}[os];
  const cpu = {x64:'amd64', arm64:'arm64'}[arch];
  return system && cpu ? `${system}-${cpu}` : null;
}
function resolveEngine(root, os = process.platform, arch = process.arch) {
  const key = platformKey(os, arch);
  const exe = os === 'win32' ? 'jike-archive.exe' : 'jike-archive';
  const index = path.join(root, 'engines.json');
  if (fs.existsSync(index)) {
    if (!key) throw Error('通用包仅支持 macOS / Windows / Linux 的 x64 或 ARM64 原生 Agent；WSL 或云端不是 Windows 本机。');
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
  if (root === path.join(repo,'.agents','skills','jike-archive') && fs.existsSync(path.join(repo, 'yearbook_cli.go'))) {
    const dev = process.env.JIKE_ARCHIVE_BIN || path.join(repo, os === 'win32' ? exe : 'jike-archive-macos');
    if (path.isAbsolute(dev) && fs.existsSync(dev)) return dev;
  }
  return null;
}
// The digest and immutable engine revision travel with the installed Skill.
// Only the public platform asset is requested. No archive or login data is read.
async function cachedEngine(root, offline, {
  key=platformKey(process.platform,process.arch),
  cache=path.join(require('node:os').homedir(),'.cache','jike-archive','engines'),
  request=fetch
}={}) {
  if (!key || !/^(darwin|windows|linux)-(amd64|arm64)$/.test(key))
    throw Error('需要 macOS、Windows 或 Linux 的 x64 / ARM64 本地环境。');
  const manifest=path.join(root,'download.json');
  if (!fs.existsSync(manifest)) throw Error('缺少 download.json，请从 GitHub 安装整个 jike-archive 技能目录。');
  const {revision,sha256}=JSON.parse(fs.readFileSync(manifest,'utf8'));
  const digest=sha256?.[key];
  if (!/^[a-f0-9]{40}$/.test(revision) || !/^[a-f0-9]{64}$/.test(digest))
    throw Error('引擎清单无效，请重新安装完整 Skill。');
  const name=key.startsWith('windows-')?'jike-archive.exe':'jike-archive';
  const dir=path.join(cache,key,digest);
  const file=path.join(dir,name);
  const limit=32*1024*1024;
  function verify(f) {
    const st=fs.lstatSync(f);
    if (!st.isFile() || st.size>limit || crypto.createHash('sha256').update(fs.readFileSync(f)).digest('hex')!==digest)
      throw Error('引擎校验失败，已停止。请检查来源并移除损坏的缓存文件：'+file);
  }
  if (fs.existsSync(file)) {
    verify(file);
    return file;
  }
  if (offline) throw Error('离线模式未找到已验证的引擎。请先联网执行 --doctor，或使用完整离线包。');
  const url=`https://raw.githubusercontent.com/findingsea/jike-archive/${revision}/bin/${key}/${name}`;
  let res;
  try {
    res=await request(url,{redirect:'error',signal:AbortSignal.timeout(90000)});
  } catch (e) {
    throw Error('无法连接 GitHub 下载引擎，请检查网络或使用离线包。'+(e.cause?.code||e.name));
  }
  if (!res.ok || !res.body) throw Error('下载引擎失败，GitHub HTTP '+res.status+'。请重试或使用离线包。');
  fs.mkdirSync(dir,{recursive:true,mode:0o700});
  const tmp=fs.mkdtempSync(path.join(dir,'.install-'));
  const stage=path.join(tmp,name);
  try {
    let size=0;
    const fd=fs.openSync(stage,'wx',0o600);
    try {
      for await (const chunk of res.body) {
        size+=chunk.length;
        if (size>limit) throw Error('引擎超过大小限制，已停止。');
        fs.writeFileSync(fd,chunk);
      }
    } finally { fs.closeSync(fd); }
    verify(stage);
    if (!key.startsWith('windows-')) fs.chmodSync(stage,0o700);
    try { fs.renameSync(stage,file); }
    catch (e) { if (!fs.existsSync(file)) throw e; }
    verify(file);
    return file;
  } finally { fs.rmSync(tmp,{recursive:true,force:true}); }
}
async function main(args) {
  if (Number(process.versions.node.split('.')[0]) < 20) throw Error('需要本机 Node.js 20+；不会自动安装依赖。');
  if (args[0] === '--help') {
    console.log('即刻档案 | open [--data-dir DIR] | status [--data-dir DIR] | analyze [--data-dir DIR | --input FILE | --demo] | backup --data-dir DIR --out FILE [--previous] | yearbook --help');
    return 0;
  }
  const bin = resolveEngine(__dirname) || await cachedEngine(__dirname,args.includes('--offline'));
  const run = (a, stdio = 'inherit', extraEnv = {}) => {
    const p = spawnSync(bin, a, {stdio, shell:false, windowsHide:true, env:{...process.env, ...extraEnv, JIKE_YEARBOOK_NODE:process.execPath}});
    if (p.error) throw Error(`本机无法运行即刻档案：${p.error.code || p.error.message}。请检查解压权限和设备策略，不要关闭系统防护。`);
    if (p.status === null) throw Error(`运行中断：${p.signal || '未知原因'}`);
    return p.status;
  };
  if (args[0] === '--doctor' && (args.length===1 || (args.length===2 && args[1]==='--offline'))) {
    const rc = run(['yearbook','export','--help'], 'ignore');
    console.log(JSON.stringify({platform:process.platform, arch:process.arch, node:process.versions.node, engine:rc === 0 ? 'ready' : 'failed', browser:'not-tested'}));
    return rc;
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
  main(process.argv.slice(2)).then(code=>{ process.exitCode=code; })
    .catch(e=>{ console.error(e.message); process.exitCode=1; });
}
module.exports = {platformKey, resolveEngine, cachedEngine};

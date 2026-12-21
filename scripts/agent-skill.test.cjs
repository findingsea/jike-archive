'use strict';
const test=require('node:test'), assert=require('node:assert/strict');
const fs=require('node:fs'),os=require('node:os'),path=require('node:path'),crypto=require('node:crypto');
const {platformKey,resolveEngine,cachedEngine}=require('../.agents/skills/jike-archive/run.cjs');
const {candidates}=require('../web/yearbook-browser.cjs');
test('platform and browser selection without access to real user profiles',()=>{
  assert.deepEqual(['darwin','win32'].flatMap(o=>['arm64','x64'].map(a=>platformKey(o,a))), ['darwin-arm64','darwin-amd64','windows-arm64','windows-amd64']);
  assert.equal(platformKey('linux','x64'),'linux-amd64');assert.equal(platformKey('linux','arm64'),'linux-arm64');assert.equal(platformKey('win32','ia32'),null);
  const list=candidates('win32',{ProgramFiles:'C:\\Program Files','ProgramFiles(x86)':'C:\\Program Files (x86)',LOCALAPPDATA:'C:\\Users\\Test User\\AppData\\Local'});
  assert(list.includes('C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe'));
  assert(list.includes('C:\\Users\\Test User\\AppData\\Local\\Google\\Chrome\\Application\\chrome.exe'));
  assert.deepEqual(candidates('win32',{},'D:\\my browser.exe'),['D:\\my browser.exe']);
  assert(candidates('darwin',{}).includes('/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge'));
});
test('verify selected bundled engine and fail closed on missing or corrupt bytes',t=>{
  const root=fs.mkdtempSync(path.join(os.tmpdir(),'skill test-')); t.after(()=>fs.rmSync(root,{recursive:true,force:true}));
  const bin=path.join(root,'bin','windows-amd64','jike-archive.exe');fs.mkdirSync(path.dirname(bin),{recursive:true});fs.writeFileSync(bin,'fixture');
  fs.writeFileSync(path.join(root,'engines.json'),JSON.stringify({sha256:{'windows-amd64':crypto.createHash('sha256').update('fixture').digest('hex')}}));
  assert.equal(resolveEngine(root,'win32','x64'),bin);assert.throws(()=>resolveEngine(root,'darwin','arm64'),/不完整/);
  fs.writeFileSync(bin,'changed');assert.throws(()=>resolveEngine(root,'win32','x64'),/校验失败/);
});

test('link install pins a single engine, reuses verified cache and respects offline mode',async t=>{
  const root=fs.mkdtempSync(path.join(os.tmpdir(),'link test-'));
  t.after(()=>fs.rmSync(root,{recursive:true,force:true}));
  const key='linux-arm64', revision='a'.repeat(40), cache=path.join(root,'local cache');
  const body='engine', sha256={[key]:crypto.createHash('sha256').update(body).digest('hex')};
  fs.writeFileSync(path.join(root,'download.json'),JSON.stringify({revision,sha256}));
  let calls=0;
  const opts={key,cache,request:async(url,options)=>{
    calls++;
    assert.equal(url,'https://raw.githubusercontent.com/findingsea/jike-archive/'+revision+'/bin/linux-arm64/jike-archive');
    assert.equal(options.redirect,'error');
    return new Response(body);
  }};
  await assert.rejects(cachedEngine(root,true,opts),/离线/);
  assert.equal(calls,0);
  await assert.rejects(cachedEngine(root,false,{...opts,request:async()=>new Response('bad')}),/校验失败/);
  await assert.rejects(cachedEngine(root,false,{...opts,request:async()=>new Response(null,{status:404})}),/404/);
  const file=await cachedEngine(root,false,opts);
  assert.equal(fs.readFileSync(file,'utf8'),body);
  assert.equal(await cachedEngine(root,true,opts),file);
  assert.equal(await cachedEngine(root,false,opts),file);
  fs.writeFileSync(file,'tampered');
  await assert.rejects(cachedEngine(root,false,opts),/校验失败/);
  assert.equal(calls,1);
  assert.deepEqual(fs.readdirSync(path.dirname(file)),['jike-archive']);
});

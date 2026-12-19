'use strict';
const test=require('node:test'), assert=require('node:assert/strict');
const fs=require('node:fs'),os=require('node:os'),path=require('node:path'),crypto=require('node:crypto');
const {platformKey,resolveEngine}=require('../.agents/skills/jike-yearbook/run.cjs');
const {candidates}=require('../web/yearbook-browser.cjs');
test('platform and browser selection without access to real user profiles',()=>{
  assert.deepEqual(['darwin','win32'].flatMap(o=>['arm64','x64'].map(a=>platformKey(o,a))), ['darwin-arm64','darwin-amd64','windows-arm64','windows-amd64']);
  assert.equal(platformKey('linux','x64'),null);assert.equal(platformKey('win32','ia32'),null);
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

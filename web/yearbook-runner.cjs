'use strict';
// Private single-use rendering host, no public API, credentials or fixed port.
const fs=require('node:fs'), path=require('node:path'), os=require('node:os'), http=require('node:http'),crypto=require('node:crypto'), vm=require('node:vm'), {spawn}=require('node:child_process');
async function main(){
 process.umask(0o077);const args=process.argv.slice(2),out=args[args.indexOf('--out')+1];if(!out||!path.isAbsolute(out)||fs.readdirSync(out).length)throw Error('需要 CLI 新建的空输出目录');
 const read=n=>fs.readFileSync(path.join(__dirname,n),'utf8'), scripts=['annual-cards.js','town-map.js','yearbook-export.js'];const r=JSON.parse(read('report.json'));if(r.version!==1||!Number.isInteger(r.year))throw Error('不支持的年鉴格式');
 const ctx={window:{},TextEncoder,Blob,Uint8Array,DataView};vm.createContext(ctx);for(const n of scripts)vm.runInContext(read(n),ctx);const {window:w}=ctx,exp=w.yearbookExport,files=[],warnings=[];
 function write(n,b){fs.writeFileSync(path.join(out,n),b,{mode:0o600,flag:'wx'});files.push(n)}
 const md=exp.reportMD(r);write(`即刻年鉴-${r.year}.md`,md);write(`${r.year}即刻镇旅行地图.svg`,w.renderTownMap(r));
 let photo='';if(fs.existsSync(path.join(__dirname,'photo.data')))photo=read('photo.data');if(r.bestImage&&!photo)warnings.push('入选图片未加载；图片卡保留记录说明。');
 const bins=require('./yearbook-browser.cjs').candidates(process.platform,process.env,args.includes('--browser')?args[args.indexOf('--browser')+1]:undefined);const bin=bins.find(f=>fs.statSync(f,{throwIfNoEntry:false})?.isFile());let status='partial';
 if(args.includes('--no-browser'))warnings.push('已指定不启动浏览器。');else if(!r.qr)warnings.push('没有有效主页二维码。');else if(!bin)warnings.push('未找到本机 Edge、Chrome 或 Chromium；可用 --browser 指定可执行文件。');else{
  const images=await render(bin,r,photo,scripts,read,w.yearbookLongHeight).catch(()=>null);if(images){const entries=[];for(let i=0;i<9;i++){const n=`${String(i+1).padStart(2,'0')}-${w.yearbookCardTitles[i]}.png`;entries.push([n,images[i]]);write(n,images[i])}write(`即刻年鉴-${r.year}.zip`,Buffer.from(await exp.reportZIP(r,entries).arrayBuffer()));if(images[9]){
   write(`即刻年鉴-${r.year}-长图.png`,images[9]);
   status='complete';
  }else warnings.push('长图生成失败，九图与报告已保留。')}else warnings.push('浏览器启动或图片渲染失败；请检查 --browser 和本机安全策略。');
 }
 if(exp.incomplete(r)){
   status='partial';
   warnings.push((r.coverage?.extraLikes||r.coverage?.extraComments?'互动统计存在差异，':'互动明细未齐，')+exp.interactionCounts(r)+'。');
 }
 const manifest={version:1,year:r.year,source:r.source,status,files:[...files,'manifest.json'],warnings};write('manifest.json',JSON.stringify(manifest,null,2)+'\n');console.log(JSON.stringify({year:r.year,status,files:files.length,warnings,output:out}));
}
async function render(bin,r,photo,scripts,read,longHeight){
 const key='/'+crypto.randomBytes(32).toString('hex')+'/', pngs=[];let child,timeout,resolve,reject;const finished=new Promise((ok,bad)=>{resolve=ok;reject=bad});const home=fs.mkdtempSync(path.join(os.tmpdir(),'yearbook-chrome-'));
 const boot=`(async()=>{const report=await(await fetch('report')).json();async function image(src){if(!src)return null;const im=new Image();im.src=src;await im.decode();return im}const qr=await image(report.qr),photo=await(await fetch('photo')).text();const assets={qr,image:await image(photo)};for(let i=0;i<9;i++){const [[name,bytes]]=await yearbookExport.renderBundle(report,assets,[i]);const res=await fetch('image/'+i,{method:'POST',body:bytes});if(!res.ok)throw Error()}
   const canvas=document.createElement('canvas');
   await drawAnnualLong(canvas,report,assets);
   const long=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'));
   if(!long)throw Error();
   await fetch('image/9',{method:'POST',body:long});
 })().catch(()=>fetch('failed',{method:'POST'}))`;
 const server=http.createServer(async(req,res)=>{const p=req.url.startsWith(key)?req.url.slice(key.length):null;const send=(code,type,body)=>{res.writeHead(code,{'Content-Type':type,'Cache-Control':'no-store','Content-Security-Policy':"default-src 'none'; script-src 'self'; img-src data:; connect-src 'self'; frame-ancestors 'none'",'X-Content-Type-Options':'nosniff'});res.end(body)};try{
 if(req.method==='GET'){if(p==='')return send(200,'text/html;charset=utf-8',`<!doctype html><meta charset="utf-8">${[...scripts,'boot'].map(n=>`<script defer src="${n}"></script>`).join('')}`);if(scripts.includes(p)||p==='boot')return send(200,'application/javascript',p==='boot'?boot:read(p));if(p==='report')return send(200,'application/json',JSON.stringify(r));if(p==='photo')return send(200,'text/plain',photo)}
 if(req.method==='POST'&&req.headers.origin===`http://127.0.0.1:${server.address().port}`){if(p==='failed'){send(200,'text/plain','');reject(Error('render'));return}if(p==='image/'+pngs.length){const chunks=[];let size=0;for await(const b of req){size+=b.length;if(size>12*1024*1024)throw Error('size');chunks.push(b)}const img=Buffer.concat(chunks);if(img.length<24||img.toString('hex',0,8)!=='89504e470d0a1a0a'||img.readUInt32BE(16)!==1080||img.readUInt32BE(20)!==(pngs.length===9?longHeight:1440))throw Error('invalid PNG');pngs.push(img);send(200,'text/plain','');if(pngs.length===10)resolve(pngs);return}}
 send(404,'text/plain','');}catch{res.destroy();reject(Error('render'))}});
 try{await new Promise((ok,bad)=>{server.once('error',bad);server.listen(0,'127.0.0.1',ok)});const url=`http://127.0.0.1:${server.address().port}${key}`;child=spawn(bin,['--headless','--disable-gpu','--disable-background-networking','--disable-extensions','--no-first-run','--no-default-browser-check','--no-proxy-server','--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1','--user-data-dir='+home,url],{stdio:'ignore'});child.on('error',()=>reject(Error('browser')));child.once('exit',()=>reject(Error('browser exited')));timeout=setTimeout(()=>reject(Error('timeout')),60000);return await finished.catch(err=>{if(pngs.length===9)return pngs;throw err})}finally{clearTimeout(timeout);if(child&&child.exitCode===null&&child.pid){const exited=new Promise(ok=>child.once('exit',ok));child.kill();await Promise.race([exited,new Promise(ok=>setTimeout(ok,600))]);if(child.exitCode===null)child.kill('SIGKILL')}server.close();server.closeAllConnections();fs.rmSync(home,{recursive:true,force:true,maxRetries:3,retryDelay:100})}
}
main().catch(e=>{console.error('年鉴导出未完成：'+e.message);process.exitCode=1});

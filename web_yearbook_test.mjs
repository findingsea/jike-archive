// Offline smoke test for the browser controller. No real profiles or network.
import test from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import {readFileSync} from 'node:fs';
const js=readFileSync(new URL('./web/annual.js', import.meta.url),'utf8');
const fixture={year:2024,years:[2024],source:'demo',name:'样例',qr:'data:image/png;base64,test',profileURL:'https://web.okjike.com/u/demo_jiker',posts:2,days:1,chars:20,likes:1,comments:2,reposts:0,months:Array(12).fill(0),mbti:{code:'',label:'样本不足',reasons:[]},circles:[],keywords:[],previous:null,bestMoment:null,bestText:null,bestImage:null};
function environment(){const els=new Map(),downloads=[],blobs=[],calls=[],renders=[];class Element{constructor(){this.children=[];this.hidden=false;this.disabled=false;this.value=''}setAttribute(k,v){this[k]=v}append(...c){this.children.push(...c)}replaceChildren(...c){this.children=c;this.firstElementChild=c[0]}click(){downloads.push(this.download)}toBlob(cb){cb(new Blob([new Uint8Array([1,2,3])]))}};const ctx={document:{getElementById(id){if(!els.has(id))els.set(id,new Element);return els.get(id)},createElement(){return new Element}},window:{renderTownMap:()=>"<svg/>",yearbookCardTitles:['年度数据汇总', '年度即刻作息', '年度即刻互动数据', '年度即刻MBTI', '年度即刻板块兴趣雷达图', '年度变化（对比前一年）', '年度即刻关键词', '年度最佳文字', '年度最佳图片'],drawAnnualCard(c,r,i,assets){renders.push([i,r.year,!!assets.qr])}},Image:class{set src(_){queueMicrotask(()=>this.onload?.())}},Option:class{},URLSearchParams,URL:{createObjectURL(b){blobs.push(b);return 'blob:fixture'},revokeObjectURL(){}},TextEncoder,DataView,Uint8Array,Blob,setTimeout:()=>1,clearTimeout(){},fetch:async url=>{calls.push(url);return {ok:true,json:async()=>structuredClone(fixture)}}};vm.runInNewContext(readFileSync(new URL('./web/yearbook-export.js',import.meta.url),'utf8'),ctx);vm.runInNewContext(js,ctx);return {els,downloads,blobs,calls,renders,ctx}}
test('yearbook: explicit demo/year, ordered nine cards and markdown in ZIP',async()=>{const {ctx,els,calls,downloads,blobs,renders}=environment();await ctx.window.openYearbook(true,2024);assert.equal(calls[0],'/demo/api/annual?year=2024&demo=1');await els.get('ybZip').onclick();assert.equal(downloads[0],'即刻年鉴-2024.zip');assert.deepEqual(renders.slice(-9).map(r=>r[0]),[0,1,2,3,4,5,6,7,8]);assert(renders.every(r=>r[1]===2024&&r[2]));const buf=Buffer.from(await blobs[0].arrayBuffer());assert.equal(buf.readUInt16LE(buf.length-12),10);assert(buf.includes(Buffer.from('年度总结.md')));assert(buf.includes(Buffer.from('年度最佳图片.png')));assert(buf.includes(Buffer.from('02-年度即刻作息.png')));assert(buf.includes(Buffer.from('03-年度即刻互动数据.png')))});
test('missing account QR leaves report available without exporting misleading cards',async()=>{const {ctx,els,downloads}=environment();ctx.fetch=async()=>({ok:true,json:async()=>({...fixture,qr:'',profileURL:''})});await ctx.window.openYearbook(false,2024);assert(els.get('ybZip').disabled);els.get('ybMd').onclick();assert.equal(downloads[0],'即刻年鉴-2024.md')});

test('annual rhythm and partner posters use the selected-year measurements',()=>{
 const ctx={window:{}};vm.runInNewContext(readFileSync(new URL('./web/annual-cards.js',import.meta.url),'utf8'),ctx);
 const labels=[];const painter={measureText:v=>({width:v.length*8}),fillText:v=>labels.push(v),fillRect(){}};
 const canvas={getContext:()=>painter},r={...fixture,hours:Array(24).fill(0),partners:[{name:'示例即友',likes:3,comments:2,score:9}]};r.hours[6]=r.hours[18]=5;
 function draw(i){labels.length=0;ctx.window.drawAnnualCard(canvas,r,i);return labels.join('\n')}
 assert.match(draw(1),/并列高峰中的首个时段[\s\S]*06:00/);assert.match(draw(2),/收到的点赞[\s\S]*示例即友[\s\S]*9/);
 r.coverage={likes:2,comments:3,extraLikes:1,extraComments:1};
 assert.match(draw(2),/档案总量[\s\S]*2 个赞、3 条评论排名/);
 delete r.coverage;
 r.hours=[];r.partners=[];assert.match(draw(1),/暂无作息记录/);assert.match(draw(2),/尚未获取点赞和评论者明细/);
});

test('Markdown explains hourly ties and does not infer unidentified partners',async()=>{
 const {ctx,els,blobs}=environment();const hours=Array(24).fill(0);hours[0]=hours[23]=1;
 ctx.fetch=async()=>({ok:true,json:async()=>({...fixture,hours,partners:[]})});
 await ctx.window.openYearbook(true,2024);els.get('ybMd').onclick();const md=await blobs[0].text();
 assert.match(md,/00 时、23 时/);assert.match(md,/收到 1 个赞、2 条评论/);assert.doesNotMatch(md,/年度最佳时刻/);
});

test('edition and card position are explicit separate labels on every poster',()=>{
 const ctx={window:{}};vm.runInNewContext(readFileSync(new URL('./web/annual-cards.js',import.meta.url),'utf8'),ctx);
 for(let i=0;i<9;i++){
  const text=[],painter={measureText:v=>({width:v.length*8}),fillText:(s,x,y)=>text.push({s,y}),fillRect(){}};
  ctx.window.drawAnnualCard({getContext:()=>painter},{...fixture,year:2026},i);
  assert(text.some(t=>t.y<112&&t.s.endsWith('2026年')));
  assert(text.some(t=>t.y>1240&&t.s===`第 ${i+1} 张 · 共 9 张`));
  assert(!text.some(t=>t.y>1240&&t.s.includes('2026')||/\d{2}\s*\/\s*09/.test(t.s)));
 }
});

test('nine visible choices drive both preview and single PNG export',async()=>{
 const {ctx,els,renders,downloads}=environment();await ctx.window.openYearbook(true,2024);
 const options=els.get('ybCards').children;assert.equal(options.length,9);
 const radio=options[7].children[0];assert.equal(radio.type,'radio');radio.checked=true;radio.onchange();assert.equal(renders.at(-1)[0],7);
 await els.get('ybSingle').onclick();assert.equal(downloads[0],'2024-08-年度最佳文字.png');
});


test('town highlights up to six major districts without inflating displayed visits',()=>{
 const ctx={window:{}};vm.runInNewContext(readFileSync(new URL('./web/town-map.js',import.meta.url),'utf8'),ctx);
 const circles=Array.from({length:40},(_,i)=>({name:'街区<&'+i,count:i+1})),r={year:2026,circles};const {major,total,visits}=ctx.window.selectTownDistricts(r);assert.equal(major.length,6);assert.equal(major[0].count,40);assert.equal(total,820);assert.equal(visits,225);
 const svg=ctx.window.renderTownMap(r);for(const c of major)assert(svg.includes(`<title>街区&lt;&amp;${c.count-1} · ${c.count} 次到访</title>`));assert(!svg.includes('街区&lt;&amp;0 ·'));assert.equal(svg,ctx.window.renderTownMap(r));assert(ctx.window.renderTownMap({year:2025,circles:[]}).includes('没有带圈子的发帖记录'));assert.equal(ctx.window.selectTownDistricts({circles:[{name:'a',count:1}]}).major.length,1);
});

test('long poster has nine chapters, no map and one footer',async()=>{
 const labels=[], images=[];
 const ctx={window:{renderTownMap:()=>'<svg/>'},Image:class{async decode(){}}};
 vm.runInNewContext(readFileSync(new URL('./web/annual-cards.js',import.meta.url),'utf8'),ctx);
 const painter={measureText:v=>({width:v.length*8}),fillText:v=>labels.push(v),fillRect(){},
   save(){},restore(){},translate(){},drawImage:im=>images.push(im)};
 const canvas={getContext:()=>painter};
 await ctx.window.drawAnnualLong(canvas,fixture,{});
 assert.deepEqual([canvas.width,canvas.height],[1080,10160]);
 assert.deepEqual(labels.filter(t=>ctx.window.yearbookCardTitles.includes(t)),Array.from(ctx.window.yearbookCardTitles));
 assert.equal(images.length,0);
 assert.equal(labels.filter(t=>t==='主页码缺失').length,1);
 assert(!labels.some(t=>t.includes('共 9 张')));
});

test('long PNG download uses selected year and discards stale rendering',async()=>{
 const {ctx,els,downloads}=environment();
 await ctx.window.openYearbook(true,2024);
 let finish;
 ctx.window.drawAnnualLong=()=>new Promise(resolve=>{finish=resolve});
 const first=els.get('ybLongSave').onclick();
 await Promise.resolve();
 ctx.fetch=async()=>({ok:true,json:async()=>({...fixture,year:2025,years:[2025]})});
 await ctx.window.openYearbook(true,2025);
 finish();await first;
 assert.equal(downloads.length,0);
 ctx.window.drawAnnualLong=async()=>{};
 await els.get('ybLongSave').onclick();
 assert.deepEqual(downloads,['即刻年鉴-2025-长图.png']);
});

test('coastal town keeps topic counts and distinguishes photography landmarks',()=>{
 const ctx={window:{}};
 vm.runInNewContext(readFileSync(new URL('./web/town-map.js',import.meta.url),'utf8'),ctx);
 const circles=['随手拍张照','一起拍写真','手机摄影交流站'].map((name,i)=>({name,count:7-i}));
 const svg=ctx.window.renderTownMap({name:'A<&',year:2026,circles});
 assert.match(svg,/Hi, A&lt;&amp;/);
 assert.match(svg,/3 个圈子留下了 18 条动态/);
 assert.match(svg,/图中 3 处地标，共到访 18 次/);
 assert.deepEqual([...svg.matchAll(/data-landmark="(\w+)"/g)].map(m=>m[1]),['camera','portrait','phone']);
 assert.doesNotMatch(svg,/NaN|undefined|<image /);
});

test('年鉴自动补齐真实档案，明细不足也只尝试一次，完整榜单直接复用',async()=>{
 for(const complete of [true,false]){
  const {ctx,els}=environment();
  const calls=[];
  ctx.fetch=async (url,options)=>{
   calls.push([url,options?.method]);
   return {ok:true,json:async()=>({...fixture,source:'jike_private_api',coverage:complete?{likes:1,comments:2}:{likes:0,comments:0}})};
  };
  await ctx.window.openYearbook(false,2024);
  await new Promise(resolve=>setImmediate(resolve));
  assert.equal(calls.length,complete?1:3);
  if(!complete)assert.deepEqual(calls[1],['/api/annual/interactions?year=2024','POST']);
  assert.equal(els.get('ybZip').disabled,false);
 }
});

test('切换年份保留长图预览，下载使用核对后的榜单',async()=>{
 const {ctx,els,downloads}=environment();
 let finish;
 const pending=new Promise(resolve=>{finish=resolve});
 const shown=[];
 ctx.window.drawAnnualLong=async(canvas,r)=>{shown.push([r.year,r.coverage.likes])};
 const full={likes:1,comments:2};
 let ready=false;
 ctx.fetch=async url=>{
   if(url.includes('/interactions?')){await pending;ready=true;return {ok:true,json:async()=>full}}
   const year=Number(url.split('year=')[1]);
   return {ok:true,json:async()=>({...fixture,year,years:[2026,2025,2018],source:'jike_private_api',coverage:year===2018&&!ready?{likes:0,comments:0}:full})};
 };
 await ctx.window.openYearbook(false,2026);
 await els.get('ybLongPreview').onclick();
 for(const year of [2025,2018]){
   await els.get('ybYear').onchange({target:{value:String(year)}});
   assert.equal(els.get('ybLongCanvas').hidden,false);
   assert.equal(els.get('ybLongSave').disabled,false);
   assert.equal(shown.at(-1)[0],year);
 }
 const saving=els.get('ybLongSave').onclick();
 await new Promise(resolve=>setImmediate(resolve));
 assert.equal(downloads.length,0);
 finish();
 await saving;
 assert.deepEqual(downloads,['即刻年鉴-2018-长图.png']);
 await new Promise(resolve=>setImmediate(resolve));
 assert.deepEqual(shown.at(-1),[2018,1]);
 assert.equal(els.get('ybLongCanvas').hidden,false);
});

test('2019 年互动仍有缺口时，下载前说明核对结果并允许取消',async()=>{
 const {ctx,els,downloads}=environment();
 const report={...fixture,source:'jike_private_api',year:2019,years:[2019],coverage:{likes:1,comments:1}};
 ctx.fetch=async()=>({ok:true,json:async()=>structuredClone(report)});
 let question;
 ctx.confirm=message=>{question=message;return false};
 ctx.window.drawAnnualLong=async()=>{};
 await ctx.window.openYearbook(false,2019);
 await els.get('ybLongSave').onclick();
 assert.match(question,/点赞 1\/1，评论 1\/2/);
 assert.deepEqual(downloads,[]);
 ctx.confirm=()=>true;
 await els.get('ybLongSave').onclick();
 assert.deepEqual(downloads,['即刻年鉴-2019-长图.png']);
});

// Offline smoke test for the browser controller. No real profiles or network.
import test from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import {readFileSync} from 'node:fs';
const js=readFileSync(new URL('./web/annual.js', import.meta.url),'utf8');
const fixture={year:2024,years:[2024],source:'demo',name:'样例',qr:'data:image/png;base64,test',profileURL:'https://web.okjike.com/u/demo_jiker',posts:2,days:1,chars:20,likes:1,comments:2,reposts:0,months:Array(12).fill(0),mbti:{code:'',label:'样本不足',reasons:[]},circles:[],keywords:[],previous:null,bestMoment:null,bestText:null,bestImage:null};
function environment(){const els=new Map(),downloads=[],blobs=[],calls=[],renders=[];class Element{constructor(){this.children=[];this.hidden=false;this.disabled=false;this.value=''}append(...c){this.children.push(...c)}replaceChildren(...c){this.children=c}click(){downloads.push(this.download)}toBlob(cb){cb(new Blob([new Uint8Array([1,2,3])]))}};const ctx={document:{getElementById(id){if(!els.has(id))els.set(id,new Element);return els.get(id)},createElement(){return new Element}},window:{renderTownMap:()=>"<svg/>",yearbookCardTitles:['年度数据汇总', '年度即刻作息', '年度即刻互动关系', '年度即刻MBTI', '年度即刻板块兴趣雷达图', '年度变化（对比前一年）', '年度即刻关键词', '年度最佳文字', '年度最佳图片'],drawAnnualCard(c,r,i,assets){renders.push([i,r.year,!!assets.qr])}},Image:class{set src(_){queueMicrotask(()=>this.onload?.())}},Option:class{},URLSearchParams,URL:{createObjectURL(b){blobs.push(b);return 'blob:fixture'},revokeObjectURL(){}},TextEncoder,DataView,Uint8Array,Blob,setTimeout:()=>1,clearTimeout(){},fetch:async url=>{calls.push(url);return {ok:true,json:async()=>structuredClone(fixture)}}};vm.runInNewContext(readFileSync(new URL('./web/yearbook-export.js',import.meta.url),'utf8'),ctx);vm.runInNewContext(js,ctx);return {els,downloads,blobs,calls,renders,ctx}}
test('yearbook: explicit demo/year, ordered nine cards and markdown in ZIP',async()=>{const {ctx,els,calls,downloads,blobs,renders}=environment();await ctx.window.openYearbook(true,2024);assert.equal(calls[0],'/demo/api/annual?year=2024&demo=1');await els.get('ybZip').onclick();assert.equal(downloads[0],'即刻年鉴-2024.zip');assert.deepEqual(renders.slice(-9).map(r=>r[0]),[0,1,2,3,4,5,6,7,8]);assert(renders.every(r=>r[1]===2024&&r[2]));const buf=Buffer.from(await blobs[0].arrayBuffer());assert.equal(buf.readUInt16LE(buf.length-12),10);assert(buf.includes(Buffer.from('年度总结.md')));assert(buf.includes(Buffer.from('年度最佳图片.png')));assert(buf.includes(Buffer.from('02-年度即刻作息.png')));assert(buf.includes(Buffer.from('03-年度即刻互动关系.png')))});
test('missing account QR leaves report available without exporting misleading cards',async()=>{const {ctx,els,downloads}=environment();ctx.fetch=async()=>({ok:true,json:async()=>({...fixture,qr:'',profileURL:''})});await ctx.window.openYearbook(false,2024);assert(els.get('ybZip').disabled);els.get('ybMd').onclick();assert.equal(downloads[0],'即刻年鉴-2024.md')});

test('annual rhythm and partner posters use the selected-year measurements',()=>{
 const ctx={window:{}};vm.runInNewContext(readFileSync(new URL('./web/annual-cards.js',import.meta.url),'utf8'),ctx);
 const labels=[];const painter={measureText:v=>({width:v.length*8}),fillText:v=>labels.push(v),fillRect(){}};
 const canvas={getContext:()=>painter},r={...fixture,hours:Array(24).fill(0),partners:[{name:'示例即友',mentions:3,reposts:2}]};r.hours[6]=r.hours[18]=5;
 function draw(i){labels.length=0;ctx.window.drawAnnualCard(canvas,r,i);return labels.join('\n')}
 assert.match(draw(1),/并列高峰中的首个时段[\s\S]*06:00/);assert.match(draw(2),/示例即友[\s\S]*提及 3 次/);
 r.hours=[];r.partners=[];assert.match(draw(1),/暂无作息记录/);assert.match(draw(2),/暂无可识别的互动对象/);
});

test('Markdown explains hourly ties and does not infer unidentified partners',async()=>{
 const {ctx,els,blobs}=environment();const hours=Array(24).fill(0);hours[0]=hours[23]=1;
 ctx.fetch=async()=>({ok:true,json:async()=>({...fixture,hours,partners:[]})});
 await ctx.window.openYearbook(true,2024);els.get('ybMd').onclick();const md=await blobs[0].text();
 assert.match(md,/00 时、23 时/);assert.match(md,/没有可识别的提及或转发对象/);assert.doesNotMatch(md,/年度最佳时刻/);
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

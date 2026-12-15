// Annual report controller. All PNG encoding and ZIP assembly happen in this tab.
(()=>{
  const $=id=>document.getElementById(id);
  const titles=window.yearbookCardTitles;
  let revision=0, state=null, demo=false, packing=false;
  const {fmt,sections,reportMD,renderBundle,reportZIP}=window.yearbookExport;
  function node(tag,text){const e=document.createElement(tag);if(text!==undefined)e.textContent=text;return e}
  function buildReport(r){const root=$('ybReport');root.replaceChildren();const head=node('header');head.className='yb-cover';head.append(node('small',r.source==='demo'?'DEMO EDITION  /  示例年鉴':'PERSONAL EDITION  /  即刻年鉴'),node('strong',String(r.year)),node('h2',`${r.name}的表达记录`),node('p',sections(r)[0]));root.append(head);
    sections(r).slice(1).forEach((body,j)=>{const row=node('article');row.className='yb-row';row.append(node('small',String(j+2).padStart(2,'0')),node('h3',titles[j+1]),node('p',body));root.append(row)});
  }
  function loadImage(src){return new Promise(resolve=>{if(!src)return resolve(null);const im=new Image();const end=value=>{clearTimeout(timer);im.onload=im.onerror=null;resolve(value)};const timer=setTimeout(()=>{end(null);im.removeAttribute('src')},12000);im.onload=()=>end(im);im.onerror=()=>end(null);im.src=src})}
  function query(yr,d){const p=new URLSearchParams();if(yr)p.set('year',yr);if(d)p.set('demo','1');return p}
  function redraw(){if(state)window.drawAnnualCard($('ybCanvas'),state.r,selectedCard,state.assets)}
  async function open(d,yr){
    const v=++revision;demo=d;state=null;$('ybBody').hidden=true;$('ybEmpty').hidden=true;$('ybYear').disabled=true;$('ybStatus').textContent='正在编排年度报告…';
    try{const res=await fetch('/api/annual?'+query(yr,d));const r=await res.json();if(!res.ok)throw Error(r.error||'读取年度档案失败');if(v!==revision)return;
      const qr=await loadImage(r.qr);if(v!==revision)return;
      state={r,assets:{qr,image:null}};const snapshot=state;
      $('ybYear').replaceChildren(...r.years.map(year=>new Option(year,year,false,year===r.year)));$('ybYear').disabled=!r.years.length;
      buildReport(r);
      snapshot.town=window.renderTownMap(r);$('townTitle').textContent=`${r.year}即刻镇旅行地图`;$('townArt').innerHTML=snapshot.town;
      $('townIndex').replaceChildren(...r.circles.map(c=>node('li',`${c.name} · ${fmt(c.count)} 次到访`)));
      selectedCard=0;choices[0].checked=true;$('ybBody').hidden=false;const notice=r.source==='demo'?'示例档案，二维码仅用于演示。':'基于本地已有档案，不会发布或上传。';$('ybStatus').textContent=qr?notice:'缺少有效的主页二维码，仅可预览及下载文字报告。';
      $('ybSingle').disabled=$('ybZip').disabled=!qr||packing;redraw();
      if(r.bestImage?.imageURL){$('ybStatus').textContent+=' 正在读取年度图片…';snapshot.photoReady=loadImage('/api/annual/photo?'+query(r.year,d)).then(im=>{if(state!==snapshot)return;snapshot.assets.image=im;if(im){const thumb=im.cloneNode();thumb.alt='年度最佳图片：入选动态的配图';thumb.className='yb-photo';$('ybReport').lastElementChild.append(thumb)}$('ybStatus').textContent=(qr?notice:'缺少有效主页二维码。')+(im?'':' 年度配图暂时无法读取，第九张将保留入选记录并标注图片不可用。');redraw()});}
    }catch(e){if(v!==revision)return;$('ybStatus').textContent=e.message;$('ybEmpty').hidden=false;}
  }
  function dl(blob,name){const url=URL.createObjectURL(blob),a=node('a');a.href=url;a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(url),60000)}
  async function download(all){if(!state?.assets.qr||packing)return;const snap=state,index=selectedCard;packing=true;$('ybZip').disabled=$('ybSingle').disabled=true;
    try{if(all||index===8)await snap.photoReady;if(snap!==state)return;const files=await renderBundle(snap.r,snap.assets,all?titles.keys():[index],i=>{$('ybStatus').textContent=`正在导出 ${i+1} / 9 · ${titles[i]}…`});
      if(snap!==state)return;if(all)dl(reportZIP(snap.r,files),`即刻年鉴-${snap.r.year}.zip`);else dl(new Blob([files[0][1]],{type:'image/png'}),`${snap.r.year}-${files[0][0]}`);$('ybStatus').textContent=all?'已导出九张 PNG 和年度报告。':'已导出当前卡片。';
    }catch(e){$('ybStatus').textContent='导出失败：'+e.message}finally{packing=false;$('ybSingle').disabled=$('ybZip').disabled=!state?.assets.qr}
  }
  let selectedCard=0;
  const choices=titles.map((title,i)=>{
    const label=node('label'),input=node('input');input.type='radio';input.name='yb-preview';input.checked=i===0;
    input.onchange=()=>{if(input.checked){selectedCard=i;redraw()}};
    label.append(input,node('small',String(i+1).padStart(2,'0')),node('span',title));$('ybCards').append(label);return input;
  });
  $('ybYear').onchange=e=>open(demo,e.target.value);
  $('ybMd').onclick=()=>{if(state)dl(new Blob([reportMD(state.r)],{type:'text/markdown;charset=utf-8'}),`即刻年鉴-${state.r.year}.md`)};
  $('townSave').onclick=()=>{if(state?.town)dl(new Blob([state.town],{type:'image/svg+xml;charset=utf-8'}),`${state.r.year}即刻镇旅行地图.svg`)};
  $('ybSingle').onclick=()=>download(false);$('ybZip').onclick=()=>download(true);$('ybLogin').onclick=()=>{annualAfterLogin=true;setView('welcome');document.querySelector('#startLogin').click()};$('ybDemo').onclick=async()=>{try{await enterDemo();setView('annual')}catch(e){$('ybStatus').textContent=e.message}};
  window.openYearbook=open;
})();

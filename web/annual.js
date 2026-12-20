// Annual report controller. All PNG encoding and ZIP assembly happen in this tab.
(()=>{
  const $=id=>document.getElementById(id);
  const titles=window.yearbookCardTitles;
  let revision=0, state=null, demo=false, packing=false;
  const {fmt,incomplete,interactionCounts,sections,reportMD,renderBundle,reportZIP}=window.yearbookExport;
  function node(tag,text){const e=document.createElement(tag);if(text!==undefined)e.textContent=text;return e}
  function buildReport(r,auto){const root=$('ybReport');root.replaceChildren();const head=node('header');head.className='yb-cover';head.append(node('small',r.source==='demo'?'DEMO EDITION  /  示例年鉴':'PERSONAL EDITION  /  即刻年鉴'),node('strong',String(r.year)),node('h2',`${r.name}的表达记录`),node('p',sections(r)[0]));root.append(head);
    sections(r).slice(1).forEach((body,j)=>{const row=node('article');row.className='yb-row';row.append(node('small',String(j+2).padStart(2,'0')),node('h3',titles[j+1]),node('p',body));if(j===1&&r.source==='jike_private_api'&&(r.likes||r.comments))interactionButton(row,r,auto);
      root.append(row)});
  }
  // Serialize year switches. A stale request must never replace the active report.
  let pending=Promise.resolve();
  function interactionButton(row,r,auto){
    const missing=incomplete(r);
    const button=node('button',missing?'继续补齐互动':'刷新互动榜');
    button.className='btn white';
    const note=node('p',missing?'明细未齐，榜单仅按已识别数据计算。':'已核对全部点赞和评论。');
    const hint=$('ybLongCoverage');
    hint.hidden=!missing;
    hint.textContent=missing?'互动明细未齐，长图按已有数据生成。':'';
    row.append(button,note);
    const snap=state;
    function update(){
      if(button.disabled||state!==snap)return;
      button.disabled=true;
      note.textContent='正在补齐互动，完成后自动更新年鉴。请保持页面打开。';
      const coverage=$('ybLongCoverage');
      if(missing){
        coverage.hidden=false;
        coverage.textContent='正在核对互动，长图可先预览。点击下载将等待核对完成。';
      }
      snap.interactionReady=pending=pending.then(async()=>{
        if(state!==snap)return;
        try{
          const res=await fetch('/api/annual/interactions?year='+r.year+(missing?'':'&force=1'),{method:'POST'});
          const result=await res.json();
          if(!res.ok){
            note.textContent=result.error||'查询失败，可稍后继续。';
            if(res.status===401){
              button.textContent='重新扫码同步';
              button.onclick=()=>location.assign('/?reauthorize=1');
            }
            return;
          }
          if(state!==snap)return;
          const latest=await fetch('/api/annual?'+query(r.year,false));
          const updated=await latest.json();
          if(state!==snap)return;
          if(!latest.ok||updated.year!==r.year||updated.username!==r.username)throw Error();
          r.coverage=updated.coverage;
          r.partners=updated.partners;
          // Refresh just the interaction chapter. Keep the current photo and open poster.
          row.replaceChildren(node('small','03'),node('h3',titles[2]),node('p',sections(r)[2]));
          interactionButton(row,r,false);
          redraw();
          if(!poster.hidden)await window.drawAnnualLong(poster.firstElementChild,r,snap.assets);
        }catch(e){note.textContent='查询中断，已完成的动态可续传。'}
        finally{
          snap.interactionReady=null;
          button.disabled=false;
          if(state===snap && missing && button.isConnected){
            coverage.textContent=note.textContent+' 长图按已有数据生成。';
          }
        }
      });
    }
    button.onclick=update;
    if(auto&&missing)update();
  }
  function loadImage(src){return new Promise(resolve=>{if(!src)return resolve(null);const im=new Image();const end=value=>{clearTimeout(timer);im.onload=im.onerror=null;resolve(value)};const timer=setTimeout(()=>{end(null);im.removeAttribute('src')},12000);im.onload=()=>end(im);im.onerror=()=>end(null);im.src=src})}
  function query(yr,d){const p=new URLSearchParams();if(yr)p.set('year',yr);if(d)p.set('demo','1');return p}
  function redraw(){if(state)window.drawAnnualCard($('ybCanvas'),state.r,selectedCard,state.assets)}
  const preview=$('ybLongPreview'), save=$('ybLongSave'), poster=$('ybLongCanvas');
  function showPoster(show){
    poster.hidden=!show;
    preview.textContent=show?'收起长图':'预览长图';
    preview.setAttribute('aria-expanded',String(show));
    if(!show)poster.replaceChildren();
  }
  let keepPreview=false;
  async function longPoster(download){
    const snap=state;
    if(!snap?.assets.qr||preview.disabled)return;
    if(!download){
      keepPreview=poster.hidden;
      if(!keepPreview)return showPoster(false);
    }
    preview.disabled=save.disabled=true;
    const status=$('ybStatus');
    status.textContent='正在生成年度长图…';
    try{
      if(download){
        if(snap.interactionReady)status.textContent='正在等待互动核对，结束后将生成长图…';
        await snap.photoReady;
        if(snap.interactionReady)await snap.interactionReady;
        if(state!==snap)return;
        const r=snap.r;
        if(r.source==='jike_private_api' && incomplete(r)){
          const counts=interactionCounts(r);
          if(!confirm(counts+'。互动榜仅依据已识别的明细，仍要下载这份长图吗？')){
            status.textContent='已取消下载。'+counts+'。';
            return;
          }
        }
      }
      if(state!==snap)return;
      const canvas=node('canvas');
      await window.drawAnnualLong(canvas,snap.r,snap.assets);
      if(state!==snap)return;
      if(download){
        const blob=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'));
        if(state!==snap)return;
        if(!blob)throw Error('浏览器无法编码此尺寸，请换用桌面浏览器');
        dl(blob,`即刻年鉴-${snap.r.year}-长图.png`);
      }else{
        canvas.setAttribute('aria-label',snap.r.year+' 年度总结长图预览');
        poster.replaceChildren(canvas);
        showPoster(true);
      }
      status.textContent=(download?'已导出年度长图。':'长图已生成。')+(snap.loadingPhoto?' 正在读取年度图片…':snap.r.bestImage&&!snap.assets.image?' 年度配图不可用，已保留文字。':'');
    }catch(e){if(state===snap)status.textContent='长图生成失败：'+e.message}
    finally{if(state===snap)preview.disabled=save.disabled=false}
  }
  preview.onclick=()=>longPoster(false);
  save.onclick=()=>longPoster(true);
  async function open(d,yr,auto=true){
    showPoster(false);
    preview.disabled=save.disabled=true;
    const v=++revision;demo=d;state=null;$('ybBody').hidden=true;$('ybEmpty').hidden=true;$('ybYear').disabled=true;$('ybStatus').textContent='正在编排年度报告…';
    try{const res=await fetch((d?'/demo':'')+'/api/annual?'+query(yr,d));const r=await res.json();if(!res.ok)throw Error(r.error||'读取年度档案失败');if(v!==revision)return;
      const qr=await loadImage(r.qr);if(v!==revision)return;
      state={r,assets:{qr,image:null}};const snapshot=state;
      $('ybYear').replaceChildren(...r.years.map(year=>new Option(year,year,false,year===r.year)));$('ybYear').disabled=!r.years.length;

      $('ybLongTitle').textContent=r.year+' 年长图总结';
      $('ybLongCoverage').hidden=true;
      snapshot.town=window.renderTownMap(r);$('townTitle').textContent=`${r.year}即刻镇旅行地图`;$('townArt').innerHTML=snapshot.town;
      $('townIndex').replaceChildren(...r.circles.map(c=>node('li',`${c.name} · ${fmt(c.count)} 次到访`)));
      selectedCard=0;choices[0].checked=true;$('ybBody').hidden=false;const notice=r.source==='demo'?'示例档案，二维码仅用于演示。':'年鉴在本机生成，导出后可自行分享。';$('ybStatus').textContent=qr?notice:'缺少有效的主页二维码，仅可预览及下载文字报告。';
      preview.disabled=save.disabled=!qr;
      $('ybSingle').disabled=$('ybZip').disabled=!qr||packing;redraw();
      $('ybMd').disabled=false;
      buildReport(r,auto&&!d);
      if(r.bestImage?.imageURL){
        snapshot.loadingPhoto=true;
        $('ybStatus').textContent+=' 正在读取年度图片…';
        snapshot.photoReady=loadImage((d?'/demo':'')+'/api/annual/photo?'+query(r.year,d)).then(im=>{if(state!==snapshot)return;snapshot.loadingPhoto=false;snapshot.assets.image=im;if(im){const thumb=im.cloneNode();thumb.alt='年度最佳图片：入选动态的配图';thumb.className='yb-photo';$('ybReport').lastElementChild.append(thumb)}$('ybStatus').textContent=(qr?notice:'缺少有效主页二维码。')+(im?'':' 年度配图暂时无法读取，第九张将保留入选记录并标注图片不可用。');redraw();
          if(im&&!poster.hidden)window.drawAnnualLong(poster.firstElementChild,r,snapshot.assets);
        });
      }
      if(keepPreview&&qr)await longPoster(false);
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
  $('ybSingle').onclick=()=>download(false);$('ybZip').onclick=()=>download(true);$('ybLogin').onclick=()=>{annualAfterLogin=true;setView('welcome');document.querySelector('#startLogin').click()};$('ybDemo').onclick=()=>enterDemo('#annual');
  window.openYearbook=open;
})();

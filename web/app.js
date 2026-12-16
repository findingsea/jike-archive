const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)];
let archive=null, publication=null, currentRange='all', activeCircle=null, currentChapter='career', cardType='interest', pollAbort=null;
// Each mode is a separate page and API namespace (also isolates concurrent tabs).
const mode=location.pathname==='/demo/'?'demo':'real';
const scopedURL=url=>mode==='demo'?'/demo'+url:url;
const sectionDefs=[['summary','档案摘要'],['career','生涯总览'],['rhythm','表达节奏'],['interests','兴趣地图'],['echo','回响概览'],['persona','即刻人格']];
const toast=msg=>{const el=$('#toast');el.textContent=msg;el.classList.add('show');setTimeout(()=>el.classList.remove('show'),2600)};
const api=async(url,opt={})=>{const r=await fetch(scopedURL(url),opt);let data={};try{data=await r.json()}catch{}if(!r.ok)throw Object.assign(new Error(data.error||`请求失败 ${r.status}`),{status:r.status});return data};
const postJSON=(url,data,method='POST')=>api(url,{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(data||{})});
const num=n=>Number(n||0).toLocaleString('zh-CN');
const pct=n=>`${(Number(n||0)*100).toFixed(1)}%`;
const esc=v=>String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const asArray=v=>Array.isArray(v)?v:[];
const fmtDate=v=>{const d=new Date(v);return isNaN(d)?'—':d.toLocaleDateString('zh-CN')};
const year=v=>{const d=new Date(v);return isNaN(d)?'—':d.getFullYear()};

function setView(name){
  const has=!!archive;
  const ids={annual:'annualView',welcome:'welcome',archive:has?'archiveView':'welcome',analysis:'analysisView',publish:'publishView',public:'publicView',share:'shareView',settings:'settingsView'};
  $$('.view').forEach(v=>v.hidden=true);
  const target=$(`#${ids[name]||ids.archive}`);if(target)target.hidden=false;
  $$('.nav-item,.bottom-nav button').forEach(b=>b.classList.toggle('active',b.dataset.view===name));
  $('#sideNav').classList.remove('open');window.scrollTo({top:0,behavior:'smooth'});
  if(name==='analysis'&&archive)renderChapter();
  if(name==='publish'&&archive)renderPublicationEditor();
  if(name==='public'&&archive)renderPublicPage();
  if(name==='share'&&archive)drawShareCard();
  if(name==='annual')openYearbook(mode==='demo');
  if(name==='settings')loadStatus();
  if(name==='welcome'){$('#connectSheet').hidden=false}
}
$$('[data-view], [data-view-jump]').forEach(b=>b.onclick=()=>setView(b.dataset.view||b.dataset.viewJump));
$('#mobileMenuBtn').onclick=()=>$('#sideNav').classList.toggle('open');
$('#privacyBtn').onclick=()=>{document.body.classList.toggle('private');toast(document.body.classList.contains('private')?'已开启隐私模式':'已关闭隐私模式')};
$$('[data-section-scroll]').forEach(b=>b.onclick=()=>{setView('archive');setTimeout(()=>$( `#${b.dataset.sectionScroll}`)?.scrollIntoView({behavior:'smooth'}),80)});
$('#closeConnect').onclick=()=>$('#connectSheet').hidden=true;

$('#startLogin').onclick=async()=>{
  $('#connectSheet').hidden=false;$('#connectSheet').scrollIntoView({behavior:'smooth'});
  try{
    $('#loginStatus').textContent='正在创建二维码…';
    const data=await postJSON('/api/auth/start');
    $('#qrPlaceholder').hidden=true;$('#qrImage').hidden=false;$('#qrImage').src=data.qr;
    $('#loginStatus').textContent='请使用即刻 App 扫码并确认';
    if(pollAbort)pollAbort.abort();pollAbort=new AbortController();
    const result=await api(`/api/auth/poll?session=${encodeURIComponent(data.session)}`,{signal:pollAbort.signal});
    $('#loginStatus').textContent='扫码成功，正在获取账号信息…';
    // 登录已成功：即使资料识别失败，也保留手动同步入口。
    $('#syncBtn').disabled=false;
    let me;try{me=await api('/api/me')}catch{}
    if(me?.username){$('#username').value=me.username;$('#loginStatus').textContent=result.message;$('#syncBtn').click()}
    else{$('#loginStatus').textContent='已连接，请填写个人主页链接中的 username 后生成档案。';$('#username').focus()}
  }catch(e){if(e.name!=='AbortError'){ $('#loginStatus').textContent=e.message;toast(e.message)}}
};
let scanning=false, annualAfterLogin=false;
function scanControls(busy){
  scanning=busy;
  $('#demoToggle').disabled=busy;
  $('#demoBtn').disabled=busy;
  $$('[data-rescan]').forEach(b=>{
    b.disabled=busy;
    b.querySelector('[data-rescan-label]').textContent=busy?'扫描中…':mode==='demo'?'刷新示例':archive?.source==='import'?'重新生成':'重新扫描';
  });
}
const scanLabels={profile:'读取账号',scan:'扫描动态',analyze:'生成分析',save:'保存档案',local:'生成分析',display:'更新页面'};
let scanStages=[],lastScanStage='';
function openScan(local,demo){
  const panel=$('#scanPanel');
  scanStages=local?['local','display']:['profile','scan','analyze','save'];lastScanStage='';
  $('#scanSteps').replaceChildren(...scanStages.map(key=>{const li=document.createElement('li');li.textContent=scanLabels[key];return li}));
  $('#scanSource').textContent=local?(demo?'示例档案 · 本地刷新':'导入档案 · 本地重算'):'即刻档案 · 重新扫描';
  panel.dataset.state='busy';panel.querySelector('.scan-mark').textContent='↻';$('#scanClose').hidden=true;$('#scanCount').textContent='';
  showStage(scanStages[0]);panel.showModal();
}
function showStage(stage,pages,records){
  const i=scanStages.indexOf(stage);if(i<0)return;
  if(lastScanStage!==stage){
    lastScanStage=stage;$('#scanTitle').textContent=`正在${scanLabels[stage]}…`;
    $('#scanDetail').textContent=({profile:'正在连接即刻，读取账号资料。',scan:'按页读取动态，总页数由即刻接口决定。',analyze:'正在计算兴趣地图、表达节奏和人格分析。',save:'正在把新档案保存到本机。',local:'使用本地数据重新计算，无需连接即刻。',display:'正在展示本次生成的档案。'})[stage];
    [...$('#scanSteps').children].forEach((li,k)=>{li.classList.toggle('finished',k<i);if(k===i)li.setAttribute('aria-current','step');else li.removeAttribute('aria-current')});
  }
  if(Number.isInteger(pages)&&Number.isInteger(records))$('#scanCount').textContent=`已读取 ${num(pages)} 页 · ${num(records)} 条动态`;
}
function finishScan(error,records){
  const panel=$('#scanPanel');panel.dataset.state=error?'error':'done';panel.querySelector('.scan-mark').textContent=error?'!':'✓';
  $('#scanTitle').textContent=error?'本次生成未完成':'档案已生成';
  $('#scanDetail').textContent=error?error.message:`本次共处理 ${num(records)} 条动态。`;
  for(const li of $('#scanSteps').children){li.removeAttribute('aria-current');if(!error)li.classList.add('finished')}
  const btn=$('#scanClose');btn.hidden=false;btn.textContent=error?'关闭':'查看档案';btn.focus();
}
$('#scanClose').onclick=()=>$('#scanPanel').close();
$('#scanPanel').oncancel=e=>{if(scanning)e.preventDefault()};
async function runSync(username){
  const response=await fetch(scopedURL('/api/sync'),{method:'POST',headers:{'Content-Type':'application/json',Accept:'application/x-ndjson'},body:JSON.stringify({username,maxPages:500})});
  if(!response.ok){const data=await response.json().catch(()=>({}));throw Object.assign(new Error(data.error||`请求失败 ${response.status}`),{status:response.status})}
  const reader=response.body.getReader(),decoder=new TextDecoder();let buffer='';
  function consume(line){
    if(!line.trim())return;
    const e=JSON.parse(line);
    if(e.stage==='error')throw Object.assign(new Error(e.error||'扫描未完成'),{status:e.status});
    if(e.stage==='done'&&e.archive)return e.archive;
    showStage(e.stage,e.pages,e.records);
  }
  try{
    while(true){
      const {done,value}=await reader.read();buffer+=decoder.decode(value,{stream:!done});
      const lines=buffer.split('\n');buffer=lines.pop();if(done)lines.push(buffer);
      for(const line of lines){const result=consume(line);if(result)return result}
      if(done)throw new Error('扫描连接中断，未收到完成确认；请刷新查看本地档案状态。');
    }
  }finally{reader.releaseLock()}
}
async function scan(username){
  if(scanning)return;
  const demo=mode==='demo', local=!username&&(demo||archive?.source==='import');
  const btn=$('#syncBtn'),wasDisabled=btn.disabled;
  scanControls(true);btn.disabled=true;
  const start=performance.now();
  const elapsed=()=>{const secs=Math.floor((performance.now()-start)/1000);$('#scanElapsed').textContent=`${Math.floor(secs/60)}:${String(secs%60).padStart(2,'0')}`};
  elapsed();const timer=setInterval(elapsed,1000);
  try{
    openScan(local,demo);
    let data;
    if(local){data=await api(demo?'/api/demo':'/api/archive');showStage('display')}
    else{const account=username||archive?.profile?.username||(await api('/api/me')).username;
      if(!account)throw new Error('无法识别当前账号，请重新连接即刻');data=await runSync(account)}
    renderArchive(data);finishScan(null,data.postCount);
    if(annualAfterLogin&&!local){annualAfterLogin=false;setView('annual');$('#scanClose').textContent='查看年度总结'}
  }catch(e){
    if(e.status===401){setView('welcome');$('#loginStatus').textContent='请先扫码连接即刻，再重新扫描。'}
    finishScan(e);
  }finally{clearInterval(timer);elapsed();btn.disabled=wasDisabled;scanControls(false)}
}
$('#syncBtn').onclick=()=>{const username=$('#username').value.trim();if(!username)return toast('请输入即刻 username');scan(username)};
$$('[data-rescan]').forEach(b=>b.onclick=()=>scan());
$('#demoBtn').onclick=async()=>{try{enterDemo()}catch(e){toast(e.message)}};
async function importFile(file) {
  if (!file) return;
  try {
    const upload={method:'POST',headers:{'Content-Type':'application/json'},body:file};
    const p=await api('/api/import?preview=1',upload);
    const detail=p.replaces?`当前有 ${num(p.existingRecords)} 条记录，将被替换。替换前会保留上一版，可在设置中下载。`:'当前没有档案，将建立新档案。';
    confirmAction('导入这份备份？',`已校验 ${num(p.records)} 条动态。${detail}`,async()=>{
      const data=await api('/api/import',{...upload,headers:{...upload.headers,'X-Import-Confirmation':p.receipt}});
      renderArchive(data);toast('档案数据已导入');
    });
  } catch (e) { toast(e.message); }
}
for(const input of [$('#importFile'),$('#settingsImport')])input.onchange=e=>{const file=e.target.files[0];e.target.value='';importFile(file)};

function renderArchive(data){
  if ((data.source==='demo') !== (mode==='demo')) throw new Error('档案来源与页面模式不一致');
  archive=data;
  setView('archive');
  updateDemoToggle();scanControls(scanning);
  $('#demoBadge').hidden=data.source!=='demo';
  const name=data.profile.screenName||'一位即友';$('#profileName').textContent=name;$('#profileBio').textContent=data.profile.bio||'这是一份由本人数据生成的即刻档案';
  $('#avatar').textContent=name.slice(0,1).toUpperCase();
  const top=data.interestMaps?.all?.circles?.slice(0,4)||[];$('#profileTags').innerHTML=top.map(x=>`<span class="chip">${esc(x.name)}</span>`).join('');
  $('#profileNumbers').innerHTML=[['档案记录',data.postCount],['表达日',data.activeDays],['覆盖年份',data.yearsActive],['字段完整度',`${data.dataCompleteness}%`]].map(([l,v])=>`<div class="profile-number"><b>${esc(v)}</b><span>${l}</span></div>`).join('');
  $('#generatedAt').textContent=`生成于 ${fmtDate(data.syncedAt)}`;
  $('#archiveSentence').textContent=`从 ${year(data.firstPostAt)} 到 ${year(data.lastPostAt)}，${name} 在 ${data.activeDays} 个日子里留下 ${data.postCount} 条表达，累计约 ${num(data.estimatedCharacters)} 字。`;
  $('#summaryGrid').innerHTML=[['首次记录',fmtDate(data.firstPostAt)],['最近记录',fmtDate(data.lastPostAt)],['最长连续',`${data.longestStreak} 天`],['总回响',num(data.totalLikes+data.totalComments+data.totalReposts)]].map(([l,v])=>`<div class="summary-item"><b>${v}</b><span>${l}</span></div>`).join('');
  $('#insightList').innerHTML=(data.insights||[]).map(x=>`<div class="insight"><b>${esc(x.title)}</b><span>${esc(x.text)}</span></div>`).join('');
  $('#personaName').textContent=data.persona;$('#personaLine').textContent=data.personaLine;$('#personaEvidence').innerHTML=(data.personaEvidence||[]).map(x=>`<li>${esc(x)}</li>`).join('');
  currentRange='all';activeCircle=null;renderRangeTabs();renderInterestMap();renderRail();loadPublication();drawShareCard();
}

function renderRangeTabs(){ $$('#rangeTabs button').forEach(b=>b.classList.toggle('active',b.dataset.range===currentRange)) }
$('#rangeTabs').onclick=e=>{const b=e.target.closest('[data-range]');if(!b)return;currentRange=b.dataset.range;activeCircle=null;renderRangeTabs();renderInterestMap();drawShareCard()};
$('#yearColorToggle').onchange=renderInterestMap;

// —— 示例数据 / 真实数据切换 ——
function enterDemo(hash=''){location.assign('/demo/'+hash)}
function exitDemo(){location.assign('/')}
function updateDemoToggle(){
  const btn=$('#demoToggle');
  if(!btn)return;
  if(mode==='demo'){btn.textContent='返回真实';btn.dataset.mode='demo';btn.classList.add('active')}
  else{btn.textContent='查看示例';btn.dataset.mode='real';btn.classList.remove('active')}
}
$('#demoToggle').onclick=async()=>{
  if(mode==='demo'){await exitDemo()}
  else{await enterDemo()}
};

function layoutTreemap(items,x,y,w,h,vertical=true){
  if(!items.length)return[];if(items.length===1)return[{...items[0],x,y,w,h}];
  const total=items.reduce((s,i)=>s+i.count,0);let sum=0,split=1;
  for(;split<items.length;split++){sum+=items[split-1].count;if(sum>=total/2)break}
  const a=items.slice(0,split),b=items.slice(split),aTotal=a.reduce((s,i)=>s+i.count,0),ratio=aTotal/total;
  if(vertical){const aw=w*ratio;return [...layoutTreemap(a,x,y,aw,h,!vertical),...layoutTreemap(b,x+aw,y,w-aw,h,!vertical)]}
  const ah=h*ratio;return [...layoutTreemap(a,x,y,w,ah,!vertical),...layoutTreemap(b,x,y+ah,w,h-ah,!vertical)]
}
function palette(i){return ['#ffe411','#ffed58','#fff188','#111111','#ffd29a','#9ddcf3','#e9e9e9','#ffc4cf','#d6e9ba'][i%9]}
function renderInterestMap(){
  if(!archive)return;const map=archive.interestMaps?.[currentRange]||{circles:[],totalPosts:0,totalCircles:0};
  const rects=layoutTreemap(asArray(map.circles).sort((a,b)=>b.count-a.count),0,0,100,100,true);const yearMode=$('#yearColorToggle').checked;
  $('#interestMap').innerHTML=rects.map((r,i)=>{const tiny=r.w*r.h<500;const old=yearMode?Math.max(.45,1-(new Date().getFullYear()-r.firstYear)*.07):1;const fg=i===3?'#fff':'#111';return `<button class="tree-node ${tiny?'tiny':''} ${activeCircle===r.name?'active':''}" data-circle="${esc(r.name)}" style="left:${r.x}%;top:${r.y}%;width:${r.w}%;height:${r.h}%;background:${palette(i)};color:${fg};opacity:${old}"><b>${esc(tiny?shortName(r.name):r.name)}</b><span>${num(r.count)} 条 · ${pct(r.share)}</span></button>`}).join('');
  $('#mapStats').innerHTML=`<div class="map-stat"><b>${map.totalCircles}</b><span>兴趣圈子</span></div><div class="map-stat"><b>${num(map.totalPosts)}</b><span>圈子内容</span></div><div class="map-stat"><b>${esc(map.largestCircle||'—')}</b><span>最大兴趣</span></div>`;
  if(activeCircle){const c=asArray(map.circles).find(x=>x.name===activeCircle);renderCircleDetail(c)}else $('#circleDetail').innerHTML='<span class="detail-empty">轻触任一圈子，查看这块兴趣版图</span>';
}
function shortName(name){return name.length>5?name.slice(0,4)+'…':name}
$('#interestMap').onclick=e=>{const node=e.target.closest('[data-circle]');if(!node)return;activeCircle=node.dataset.circle;renderInterestMap()};
function renderCircleDetail(c){if(!c)return;$('#circleDetail').innerHTML=`<small>圈子档案 · 示例</small><h3>${esc(c.name)}</h3><dl><dt>发布内容</dt><dd>${num(c.count)} 条</dd><dt>档案占比</dt><dd>${pct(c.share)}</dd><dt>首次出现</dt><dd>${c.firstYear} 年</dd><dt>最近活跃</dt><dd>${fmtDate(c.lastActive)}</dd></dl><p class="detail-insight">${esc(c.insight)}</p>`}

function scanCoverage(a){
  if(a.source==='demo')return '示例数据，无需扫描';
  if(a.source==='import')return '本地导入，未验证平台覆盖范围';
  return a.scanReachedEnd?'已扫描至接口末页':'旧档案未记录扫描终点';
}
function renderRail(){const src=archive.source==='demo'?'示例数据':archive.source==='import'?'导入数据':'即刻同步';$('#railStatus').innerHTML=`<p class="muted">${src} · ${scanCoverage(archive)}</p><p><b>${archive.dataCompleteness}%</b> 字段完整度</p><p class="muted">最近更新 ${fmtDate(archive.syncedAt)}</p>`}

$('#chapterNav').onclick=e=>{const b=e.target.closest('[data-chapter]');if(!b)return;currentChapter=b.dataset.chapter;renderChapter()};
function renderChapter(){if(!archive)return;$$('#chapterNav button').forEach(b=>b.classList.toggle('active',b.dataset.chapter===currentChapter));const root=$('#chapterContent');
  if(currentChapter==='career')root.innerHTML=careerChapter();
  if(currentChapter==='rhythm')root.innerHTML=rhythmChapter();
  if(currentChapter==='interests'){root.innerHTML=`<article class="chapter-card"><h2>兴趣宇宙</h2><p class="muted">最常出现的圈子构成你的兴趣版图。完整交互地图位于档案首页。</p>${interestList()}</article>`}
  if(currentChapter==='echo')root.innerHTML=echoChapter();
  if(currentChapter==='persona')root.innerHTML=`<article class="chapter-card"><h2>${esc(archive.persona)}</h2><p class="big-sentence">${esc(archive.personaLine)}</p><h3>结论依据</h3><ul class="evidence-list">${asArray(archive.personaEvidence).map(x=>`<li>${esc(x)}</li>`).join('')}</ul><p class="muted">这是一项分析结论，可以作为自我认识的参考，不代表客观身份。</p></article>`;
  if(currentChapter==='data')root.innerHTML=dataChapter();
}
function careerChapter(){const rows=archive.yearly||[],max=Math.max(...rows.map(x=>x.posts),1);return `<article class="chapter-card"><h2>即刻生涯总览</h2><p>档案从 <b>${fmtDate(archive.firstPostAt)}</b> 开始，横跨 <b>${archive.yearsActive}</b> 个自然年。</p><div class="year-bars">${rows.map(x=>`<div class="year-bar"><b>${x.posts}</b><i style="height:${Math.max(4,x.posts/max*100)}%"></i><span>${x.year}</span></div>`).join('')}</div></article><article class="chapter-card"><h2>生涯摘要</h2>${archive.insights.map(x=>`<div class="insight"><b>${esc(x.title)}</b><span>${esc(x.text)}</span></div>`).join('')}</article>`}
function rhythmChapter(){const hours=archive.hourDistribution||[],max=Math.max(...hours,1);return `<article class="chapter-card"><h2>一天中的表达节奏</h2><p class="muted">颜色越深，表示该时段留下的内容越多。</p><div class="rhythm-grid">${hours.map((v,i)=>`<div class="rhythm-cell" style="background:rgba(255,228,17,${.16+.84*v/max})"><span>${i}:00 · ${v} 条</span></div>`).join('')}</div><p>你最常在 <b>${String(archive.topHour).padStart(2,'0')}:00</b> 左右留下表达，最长连续记录 <b>${archive.longestStreak} 天</b>。</p></article>`}
function interestList(){const rows=asArray(archive.interestMaps.all.circles);return `<div class="echo-list">${rows.map(x=>`<div class="echo-row"><b>${esc(x.name)}</b><div class="echo-track"><div class="echo-fill" style="width:${x.share*100}%"></div></div><span>${num(x.count)}</span></div>`).join('')}</div>`}
function echoChapter(){const total=archive.totalLikes+archive.totalComments+archive.totalReposts,max=Math.max(archive.totalLikes,archive.totalComments,archive.totalReposts,1);return `<article class="chapter-card"><h2>回响概览</h2><p class="muted">互动数字是采集时点快照，不代表平台官方曝光或最终互动量。</p><div class="echo-list">${[['喜欢',archive.totalLikes],['评论',archive.totalComments],['转发',archive.totalReposts]].map(([n,v])=>`<div class="echo-row"><b>${n}</b><div class="echo-track"><div class="echo-fill" style="width:${v/max*100}%"></div></div><span>${num(v)}</span></div>`).join('')}</div><p>当前档案共记录 <b>${num(total)}</b> 次回响，平均每条约 <b>${archive.postCount?(total/archive.postCount).toFixed(1):0}</b> 次。</p></article>`}
function dataChapter(){return `<article class="chapter-card"><h2>数据说明</h2><table class="data-table"><tr><td>数据来源</td><td>${esc(archive.source)}</td></tr><tr><td>覆盖范围</td><td>${fmtDate(archive.firstPostAt)} — ${fmtDate(archive.lastPostAt)}</td></tr><tr><td>最后同步</td><td>${fmtDate(archive.syncedAt)}</td></tr><tr><td>扫描状态</td><td>${scanCoverage(archive)}</td></tr><tr><td>字段完整度</td><td>${archive.dataCompleteness}% · 按动态 ID 和有效发布时间的覆盖率计算；不代表平台历史同步比例。</td></tr><tr><td>回响口径</td><td>喜欢＋评论＋转发的采集时点快照</td></tr><tr><td>兴趣地图口径</td><td>区块面积严格按圈子内容数量占比分配</td></tr></table></article>`}

async function loadPublication(){try{publication=await api('/api/publication')}catch{publication=null}}
function publicationDraft(){const circles=Object.create(null);$$('#circleSwitches input').forEach(i=>circles[i.dataset.circle]=i.checked);const sections=Object.create(null);$$('#sectionSwitches input').forEach(i=>sections[i.dataset.section]=i.checked);return {displayName:$('#pubName').value.trim(),bio:$('#pubBio').value.trim(),visibility:$('#visibility').value,noIndex:$('#noIndex').checked,allowDownload:$('#allowDownload').checked,hideExactNumbers:$('#hideExact').checked,visibleSections:sections,visibleCircles:circles}}
function renderPublicationEditor(){if(!archive)return;const p=publication||{};$('#pubName').value=p.displayName||archive.profile.screenName||'';$('#pubBio').value=p.bio||archive.personaLine||'';$('#visibility').value=p.visibility||'link';$('#noIndex').checked=p.noIndex!==false;$('#allowDownload').checked=p.allowDownload!==false;$('#hideExact').checked=!!p.hideExactNumbers;
  $('#sectionSwitches').innerHTML=sectionDefs.map(([k,n])=>`<label class="toggle-switch"><span>${n}</span><input type="checkbox" data-section="${k}" ${Object.hasOwn(p.visibleSections||{},k)&&p.visibleSections[k]?'checked':''}></label>`).join('');
  $('#circleSwitches').innerHTML=asArray(archive.interestMaps.all.circles).map(c=>`<label class="toggle-switch"><span>${esc(c.name)} <small class="muted">${c.count} 条</small></span><input type="checkbox" data-circle="${esc(c.name)}" ${Object.hasOwn(p.visibleCircles||{},c.name)&&p.visibleCircles[c.name]?'checked':''}></label>`).join('');
  $$('#publishView input,#publishView textarea,#publishView select').forEach(x=>x.oninput=updatePublicationPreview);updatePublicationPreview()}
function updatePublicationPreview(){const d=publicationDraft(),visible=Object.values(d.visibleCircles).filter(Boolean).length,sections=Object.values(d.visibleSections).filter(Boolean).length;$('#visibleCircleCount').textContent=`${visible} 个`;$('#uploadSummary').textContent=`本次将公开 ${sections} 个档案章节、${visible} 个兴趣圈子`;$('#publicPreview').innerHTML=publicPreviewHTML(d)}
function publicPreviewHTML(d){const map=archive.interestMaps.all,shown=asArray(map.circles).filter(c=>d.visibleCircles[c.name]);return `<div class="preview-phone"><div class="preview-head"><small>即刻档案 · ${d.visibility==='link'?'持链接可见':'公开可见'}</small><h3>${esc(d.displayName||'匿名即友')}</h3><p>${esc(d.bio||'一份由本人选择公开的即刻档案')}</p></div><div class="preview-body">${d.visibleSections.persona?`<span class="analysis-badge">${esc(archive.persona)}</span>`:''}${d.visibleSections.interests?`<div class="preview-map">${previewTreemap(shown)}</div>`:''}${d.visibleSections.summary?`<p class="muted">${d.hideExactNumbers?'约 '+Math.round(archive.postCount/10)*10:archive.postCount} 条档案记录 · ${shown.length} 个公开圈子</p>`:''}</div></div>`}
function previewTreemap(circles){circles=asArray(circles);if(!circles.length)return '<span class="detail-empty">暂未选择公开圈子</span>';const rects=layoutTreemap(circles,0,0,100,100);return rects.map((r,i)=>`<div class="tree-node tiny" style="left:${r.x}%;top:${r.y}%;width:${r.w}%;height:${r.h}%;background:${palette(i)}"><b>${esc(shortName(r.name))}</b></div>`).join('')}
$('#savePublication').onclick=()=>{const d=publicationDraft();const visible=Object.values(d.visibleCircles).filter(Boolean).length;if(!d.displayName)return toast('请填写公开名称');openModal(`<h2>确认发布公开档案？</h2><p>本次将公开 <b>${Object.values(d.visibleSections).filter(Boolean).length}</b> 个档案章节和 <b>${visible}</b> 个兴趣圈子。</p><p class="muted">不会上传 Token、原始记录或未选择的圈子。</p><div class="modal-actions"><button class="btn white full" id="cancelPublish">取消</button><button class="btn yellow full" id="confirmPublish">确认发布</button></div>`);$('#cancelPublish').onclick=closeModal;$('#confirmPublish').onclick=async()=>{try{publication=await postJSON('/api/publication',d,'PUT');closeModal();toast('公开档案已发布');renderPublicationEditor()}catch(e){toast(e.message)}}}
$('#openPublicArchive').onclick=()=>{if(!publication?.publishedAt)return toast('请先发布公开档案');setView('public')};
async function renderPublicPage(){
  const root=$('#publicPageContent');root.innerHTML='<div class="chapter-card">正在读取公开快照…</div>';
  try{const p=await api('/api/public/archive'),s=p.sections||{},circles=asArray(p.visibleCircles);const summaryLine=p.hideExactNumbers?'公开档案由本人选编':`${num(p.postCount)} 条档案记录 · ${num(p.activeDays)} 个表达日 · ${num(p.yearsActive)} 个自然年`;
    root.innerHTML=`<article class="public-profile"><div class="public-profile-head"><small>本人选择公开 · ${p.visibility==='link'?'持链接可见':'公开可见'}</small><h1>${esc(p.displayName||'一位即友')}</h1><p>${esc(p.bio||'一份由本人选编的即刻档案')}</p></div><div class="public-profile-body">${s.summary?`<section class="public-section"><h2>档案摘要</h2><p>${summaryLine}</p></section>`:''}${s.interests?`<section class="public-section"><h2>兴趣地图</h2><p class="muted">区块面积代表在该圈子发布的内容数量。</p><div class="public-map">${previewTreemap(circles)}</div></section>`:''}${s.persona?`<section class="public-section"><span class="analysis-badge">即刻人格</span><h2>${esc(p.persona)}</h2><p>${esc(p.personaLine)}</p></section>`:''}</div></article><div class="public-cta"><h2>你在即刻留下了怎样的自己？</h2><p>在本机生成一份属于你的即刻档案。</p><button class="btn dark" id="publicCTA">生成我的档案</button></div>`;$('#publicCTA').onclick=()=>{setView('welcome');$('#connectSheet').hidden=false;setTimeout(()=>$('#connectSheet').scrollIntoView({behavior:'smooth'}),80)}}catch(e){root.innerHTML=`<div class="chapter-card"><h2>公开档案不可用</h2><p>${esc(e.message)}</p></div>`}
}

$('#shareTypeTabs').onclick=e=>{const b=e.target.closest('[data-card]');if(!b)return;cardType=b.dataset.card;$$('#shareTypeTabs button').forEach(x=>x.classList.toggle('active',x===b));drawShareCard()};
['shareHideName','shareHideNumbers','shareTopN'].forEach(id=>$(`#${id}`).onchange=drawShareCard);
// A single 1080 × 1440 master for the preview, PNG, and native file share.
function drawShareCard(){
  if(!archive)return;
  const c=$('#shareCanvas'), x=c.getContext('2d'), a=archive;
  const hide=$('#shareHideNumbers').checked, anon=$('#shareHideName').checked;
  const paper='#fafaf8', ink='#10100f', yellow='#ffd500', gray='#65655f', line='#cecec7';
  const sans='"Helvetica Neue", "PingFang SC", "Microsoft YaHei", sans-serif', mono='Menlo, Consolas, monospace';
  const type=cardType, dark=type==='summary', fg=dark?paper:ink, bg=dark?ink:paper;
  const rows=asArray(a.yearly), latest=rows.reduce((best,r)=>!best||r.year>best.year?r:best,null);
  const issue={interest:'01',persona:'02',summary:'03'}[type];
  function rect(px,py,w,h,color){x.fillStyle=color;x.fillRect(px,py,w,h)}
  function text(value,px,py,size,width,opts={}){
    const {weight=450,color=fg,family=sans,align='left'}=opts;
    const chars=Array.from(String(value??'').replace(/[\r\n]+/g,' '));
    x.font=`${weight} ${size}px ${family}`;let valueOut=chars.join('');
    if(x.measureText(valueOut).width>width){let lo=0,hi=chars.length;while(lo<hi){const mid=Math.ceil((lo+hi)/2);if(x.measureText(chars.slice(0,mid).join('')+'…').width<=width)lo=mid;else hi=mid-1}valueOut=lo?chars.slice(0,lo).join('')+'…':''}
    x.fillStyle=color;x.textAlign=align;x.textBaseline='alphabetic';x.fillText(valueOut,px,py);
  }
  function small(str,px,py,width,color=gray){text(str,px,py,24,width,{color,family:mono})}
  function rule(y){rect(64,y,952,2,dark?'#50504c':line)}
  function ledger(label,value,y){rule(y);small(label,64,y+62,246,dark?'#cecec7':gray);text(value,1016,y+67,42,680,{align:'right'})}
  function bars(values,left,bottom,w,h,base,accent){
    const peak=Math.max(0,...values),pitch=w/values.length;
    values.forEach((v,i)=>{const height=peak&&v>0?Math.max(4,h*v/peak):2;rect(left+i*pitch,bottom-height,pitch-9,height,v===peak&&peak?accent:base)});
  }
  x.save();rect(0,0,1080,1440,bg);
  rect(64,63,32,32,yellow);text('即刻档案',112,91,32,235,{weight:650});small('EXPRESSION ARCHIVE',365,90,380,dark?'#cecec7':gray);
  text(issue+' / 03',1016,90,27,175,{align:'right',family:mono});rule(124);
  if(type==='interest'){
    small('ATLAS   /   兴趣分布',64,204,720);
    text('我的兴趣地图',59,355,118,960,{weight:500});
    const all=asArray(a.interestMaps?.all?.circles).filter(r=>r.count>0),n=$('#shareTopN').value;
    const selected=n==='all'?all:all.slice(0,Number(n));
    small(n==='all'?'全部圈子 · 面积按发帖量分配':`前 ${n} 个圈子 · 面积按发帖量分配`,66,420,950);
    const tones=[yellow,ink,'#d5d5cb','#e6e6df','#bebeb4','#f1f1e9'];
    if(selected.length){layoutTreemap(selected,64,477,952,590).forEach((r,i)=>{
      const w=r.w-4,h=r.h-4;if(w<=0||h<=0)return;
      const fill=tones[i%tones.length],color=fill===ink?paper:ink;
      x.save();x.beginPath();x.rect(r.x,r.y,w,h);x.clip();rect(r.x,r.y,w,h,fill);
      const pad=w>180?18:9;
      if(w>68&&h>46){const sz=Math.max(24,Math.min(i===0?52:38,h/3,w/4));text(r.name,r.x+pad,r.y+h-pad,sz,w-2*pad,{color,weight:550});
        if(!hide&&h>sz+83)small(pct(r.share),r.x+pad,r.y+pad+25,w-2*pad,color)}x.restore();
    })}else{text('还没有可绘制的圈子',64,765,48,920)}
    ledger('主要兴趣',selected[0]?.name||'暂无记录',1122);
    ledger('记录范围',hide?'全部时间':`${num(a.postCount)} 条动态`,1220);
  }else if(type==='persona'){
    small('PORTRAIT   /   表达人格',64,204,720);
    const title=(a.persona||'待点亮的即友').replace(/型即友$/,'型');
    text(title,59,350,118,963,{weight:500});text(a.personaLine,65,428,36,951,{color:gray});
    rect(64,482,952,585,yellow);
    const hours=Array.from({length:24},(_,i)=>a.hourDistribution?.[i]||0),peak=Math.max(...hours),cx=540,cy=768;
    hours.forEach((v,i)=>{const angle=i*Math.PI/12-Math.PI/2;const len=peak?147*v/peak:0;
      x.save();x.translate(cx,cy);x.rotate(angle);rect(96,-5,18+len,10,ink);x.restore()});
    text('24H',cx,cy+20,55,180,{align:'center',family:mono,color:ink});
    small('00',cx-15,516,60,ink);small('12',cx-15,1050,60,ink);small('18',cx-313,cy+8,60,ink);small('06',cx+276,cy+8,60,ink);
    ledger('表达节奏',peak?(hide?'一天中的活跃分布':`${String(a.topHour).padStart(2,'0')}:00 前后最活跃`):'暂无时间记录',1122);
    ledger('表达足迹',hide?'个人表达档案':`${num(a.activeDays)} 个活跃日`,1220);
  }else{
    small('YEARBOOK   /   年度摘要',64,206,900,'#cecec7');
    text(latest?.year||'—',48,485,304,974,{weight:300,color:yellow});
    text('这一年的表达',63,610,94,953,{weight:450});
    const months=Array.from({length:12},(_,i)=>asArray(a.monthly).find(m=>m.month===`${latest?.year}-${String(i+1).padStart(2,'0')}`)?.posts||0);
    small('每月动态分布',64,742,900,'#cecec7');bars(months,64,975,961,183,'#b9bab4',yellow);
    ['01','04','07','10','12'].forEach(m=>small(m,64+(Number(m)-1)*961/12,1020,80,'#cecec7'));
    ledger('年度动态',hide?'数量已隐藏':`${num(latest?.posts)} 条`,1095);
    ledger('活跃日 / 回响',hide?'数量已隐藏':`${num(latest?.activeDays)} 天  /  ${num(latest?.interactions)} 次`,1200);
  }
  rule(1332);text(anon?'匿名即友':a.profile?.screenName||'一位即友',64,1391,32,650);
  text(a.source==='demo'?'示例档案 · 非官方':'个人档案 · 非官方',1016,1388,24,290,{align:'right',color:dark?'#cecec7':gray});
  x.restore();
}
$('#downloadCard').onclick=()=>{if(!archive)return toast('请先建立档案');drawShareCard();const a=document.createElement('a');a.download='我的即刻档案.png';a.href=$('#shareCanvas').toDataURL('image/png');a.click();toast('分享卡已下载')};
$('#nativeShare').onclick=async()=>{try{if(!archive)return toast('请先建立档案');const blob=await new Promise(r=>$('#shareCanvas').toBlob(r,'image/png'));const file=new File([blob],'我的即刻档案.png',{type:'image/png'});if(navigator.canShare?.({files:[file]}))await navigator.share({title:'我的即刻档案',text:'这是我的即刻档案，你也来生成一份。',files:[file]});else toast('当前浏览器不支持文件分享，请下载图片后分享')}catch(e){if(e.name!=='AbortError')toast(e.message)}};
$('#printArchive').onclick=()=>{setView('archive');setTimeout(()=>{
  // Honor the share-view hide toggles for the printed/PDF output too.
  const hideName=$('#shareHideName').checked, hideNum=$('#shareHideNumbers').checked;
  const restore=[];
  const mask=(el,rep)=>{if(el){restore.push([el,el.textContent]);el.textContent=rep}};
  if(hideName){mask($('#profileName'),'一位即友');mask($('#profileBio'),'一份由本人选编的即刻档案');mask($('#avatar'),'J')}
  if(hideNum){$$('#profileNumbers .profile-number b,#summaryGrid .summary-item b').forEach(b=>{restore.push([b,b.textContent]);b.textContent='•••'})}
  window.print();
  const after=()=>{restore.forEach(([el,t])=>el.textContent=t);window.removeEventListener('afterprint',after)};
  window.addEventListener('afterprint',after);
},100)};

async function loadStatus(){if(mode==='demo'){ $('#dataStatus').textContent='示例档案 · 只读，不读取个人账号';return }try{const s=await api('/api/status');$('#previousBackup').hidden=!s.hasPreviousBackup;$('#dataStatus').innerHTML=`<div class="status-row"><span>本地档案</span><b class="${s.hasArchive?'status-ok':''}">${s.hasArchive?'已建立':'未建立'}</b></div><div class="status-row"><span>登录凭证</span><b class="${s.hasCredentials?'status-ok':''}">${s.hasCredentials?'已加密保存':'未保存'}</b></div><div class="status-row"><span>公开档案</span><b class="${s.hasPublication?'status-ok':''}">${s.hasPublication?'已发布':'未发布'}</b></div><div class="status-row"><span>最后更新</span><b>${s.lastSyncedAt?fmtDate(s.lastSyncedAt):'—'}</b></div>`}catch(e){toast(e.message)}}
$('#logoutBtn').onclick=()=>confirmAction('清除登录凭证？','档案数据会保留，但下次自动更新需要重新连接。',async()=>{await postJSON('/api/logout');toast('登录凭证已清除');loadStatus()});
$('#revokePublication').onclick=()=>confirmAction('撤回公开档案？','公开快照将立即失效，本地档案不受影响。',async()=>{await api('/api/publication',{method:'DELETE'});publication=null;toast('公开档案已撤回');loadStatus()});
$('#deleteBtn').onclick=()=>confirmAction('删除全部本地档案？','这会删除本地档案、登录凭证和公开设置，且无法撤销。',async()=>{await api('/api/data',{method:'DELETE'});archive=null;publication=null;closeModal();location.reload()});
function confirmAction(title,text,fn){openModal(`<h2>${title}</h2><p>${text}</p><div class="modal-actions"><button class="btn white full" id="cancelAction">取消</button><button class="btn dark full" id="confirmAction">确认</button></div>`);$('#cancelAction').onclick=closeModal;$('#confirmAction').onclick=async()=>{try{await fn();closeModal()}catch(e){toast(e.message)}}}
function openModal(html){$('#modalContent').innerHTML=html;$('#modal').hidden=false}function closeModal(){$('#modal').hidden=true}$('#modalClose').onclick=closeModal;$('#modal').onclick=e=>{if(e.target===$('#modal'))closeModal()};

(async()=>{
  if(mode==='demo'){
    $('#dataStatus').textContent='示例档案 · 只读，不读取个人账号';
    for(const el of $$('#startLogin,#ybLogin,#syncBtn,#importFile,#settingsImport,#savePublication,#openPublicArchive,#logoutBtn,#revokePublication,#deleteBtn')){
      el.disabled=true;el.title='示例模式只读，返回真实档案后可操作';
    }
  }
  try{renderArchive(await api('/api/archive'))}catch{setView('archive')}
  if(location.hash==='#annual')setView('annual');loadStatus();
})();

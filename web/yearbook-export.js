(()=>{
 const titles=window.yearbookCardTitles;
  const fmt=n=>Number(n||0).toLocaleString('zh-CN');
  function line(p){return p?`${p.date} · ${p.topic||'未标注圈子'} · ${fmt(p.likes+p.comments+p.reposts)} 次回响\n${p.content||'（无文字）'}`:'这一年没有符合条件的记录。'}
  const incomplete=r=>!!(r.coverage?.extraLikes||r.coverage?.extraComments)||r.coverage?.likes!==r.likes||r.coverage?.comments!==r.comments;
  function interactionCounts(r){
    const c=r.coverage||{};
    if(c.extraLikes||c.extraComments)return `档案总计 ${fmt(r.likes)} 赞、${fmt(r.comments)} 条评论，接口明细为 ${fmt(c.likes)} 赞、${fmt(c.comments)} 条评论，部分动态的数量不一致`;
    return `已识别点赞 ${fmt(c.likes)}/${fmt(r.likes)}，评论 ${fmt(c.comments)}/${fmt(r.comments)}`;
  }
  function interactionSummary(r){
    const c=r.coverage||{}, list=(r.partners||[]).slice(0,3);
    const lines=[`本年发布的动态共收到 ${fmt(r.likes)} 个赞、${fmt(r.comments)} 条评论。`];
    if(incomplete(r)){
      lines.push(interactionCounts(r)+'。'+(list.length?'仅按已识别明细排名。':''));
    }
    lines.push(`互动即友 TOP 3（点赞 1 分，评论 ${c.commentWeight||3} 分，排除本人）`);
    if(!list.length)lines.push((r.likes||r.comments)&&!c.likes&&!c.comments?'尚未获取互动者明细，暂无法排名。':'暂无可排名的即友。');
    list.forEach((p,i)=>lines.push(`${i+1}. ${p.name} · ${fmt(p.likes)} 赞 · ${fmt(p.comments)} 条评论 · ${fmt(p.score)} 分`));
    return lines.join('\n');
  }
  function sections(r){
    const hours=r.hours||[],peak=Math.max(0,...hours);
    const previous=r.previous, delta=(x,y)=>`${fmt(y)} → ${fmt(x)}（${x-y>=0?'+':''}${fmt(x-y)}）`;
    return [
      `在 ${fmt(r.days)} 个活跃日里，留下 ${fmt(r.posts)} 条动态、${fmt(r.chars)} 字。`,
      peak?`按本地时间统计，发帖最多的是 ${hours.map((n,i)=>n===peak?String(i).padStart(2,'0')+' 时':null).filter(Boolean).join('、')}，每个高峰时段 ${fmt(peak)} 条。仅统计带具体时间的动态，不代表在线时长。`:'所选年度暂无可统计的发帖时段。',
      interactionSummary(r),
      `${r.mbti.code||'样本不足'} · ${r.mbti.label}\n${r.mbti.reasons.join('；')}\n基于发帖行为的趣味标签，并非心理测评。`,
      r.circles.length?r.circles.slice(0,6).map(c=>`${c.name} · ${fmt(c.count)} 条`).join('　 /　 '):'暂无可用于兴趣分析的圈子记录。',
      previous?`与 ${r.year-1} 年档案相比：动态 ${delta(r.posts,previous.posts)} 条，活跃 ${delta(r.days,previous.days)} 天，互动 ${delta(r.likes+r.comments+r.reposts,previous.likes+previous.comments+previous.reposts)} 次。`:`没有 ${r.year-1} 年的记录，无法计算同比。`,
      r.keywords.length?'按含词动态数排序，每条动态同词只计一次。\n'+r.keywords.map(k=>`${k.word}（${k.count}）`).join('　'):'没有提取到可展示的关键词。',
      '仅从当年纯文字原创动态中选取，按喜欢、评论和转发总数排名。\n'+line(r.bestText),
      r.bestImage?'带可用配图的动态中回响最多；展示首张可用图片。\n'+line(r.bestImage):'这一年没有带可用图片的动态。'
    ];
  }
  function reportMD(r){const literal=s=>String(s).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replace(/[\\`*_{}\[\]()#!|]/g,'\\$&');const bodies=sections(r);bodies[0]+='\n\n逐月动态：'+r.months.map((n,i)=>`${i+1} 月 ${n} 条`).join(' · ');return `# ${literal(r.name)}的 ${r.year} 即刻年鉴\n\n${r.source==='demo'?'示例数据。':''}按本地自然年统计，仅反映当前档案。\n\n`+bodies.map((body,i)=>`## ${i+1}. ${titles[i]}\n\n${literal(body)}`).join('\n\n')+`\n\n主页：${r.profileURL||'未提供'}\n`;}
  const blobOf=c=>new Promise((resolve,reject)=>c.toBlob(b=>b?resolve(b):reject(Error('无法生成 PNG')),'image/png'));
  // ZIP store (PNG is already compressed); UTF-8 filenames, no external scripts.
  function zip(files){const enc=new TextEncoder(),local=[],central=[];let off=0,cdLen=0;const table=Array.from({length:256},(_,i)=>{for(let j=0;j<8;j++)i=i&1?(i>>>1)^0xedb88320:i>>>1;return i>>>0});
    function hdr(len,fields){const a=new Uint8Array(len),v=new DataView(a.buffer);for(const [at,n,value] of fields)v[n===2?'setUint16':'setUint32'](at,value,true);return a}
    for(const [name,data] of files){const n=enc.encode(name);let crc=0xffffffff;for(const b of data)crc=(crc>>>8)^table[(crc^b)&255];crc=(crc^0xffffffff)>>>0;const l=hdr(30,[[0,4,0x04034b50],[4,2,20],[6,2,2048],[12,2,33],[14,4,crc],[18,4,data.length],[22,4,data.length],[26,2,n.length]]);local.push(l,n,data);
      const c=hdr(46,[[0,4,0x02014b50],[4,2,20],[6,2,20],[8,2,2048],[14,2,33],[16,4,crc],[20,4,data.length],[24,4,data.length],[28,2,n.length],[42,4,off]]);central.push(c,n);cdLen+=46+n.length;off+=30+n.length+data.length}
    return new Blob([...local,...central,hdr(22,[[0,4,0x06054b50],[8,2,files.length],[10,2,files.length],[12,4,cdLen],[16,4,off]])],{type:'application/zip'});
  }
  async function renderBundle(r,assets,indices=titles.keys(),progress=()=>{}){
    const files=[];const canvas=document.createElement('canvas');canvas.width=1080;canvas.height=1440;
    for(const i of indices){progress(i);window.drawAnnualCard(canvas,r,i,assets);files.push([`${String(i+1).padStart(2,'0')}-${titles[i]}.png`,new Uint8Array(await (await blobOf(canvas)).arrayBuffer())])}return files;
  }
  function reportZIP(r,files){return zip([...files,['年度总结.md',new TextEncoder().encode(reportMD(r))]])}
  window.yearbookExport={fmt,incomplete,interactionCounts,sections,reportMD,renderBundle,reportZIP};
})();

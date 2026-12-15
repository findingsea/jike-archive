// Offline canvas edition of the yearbook. All content and images are caller-supplied.
(() => {
  'use strict';
  const W = 1080, H = 1440, L = 64, R = W - L, BODY = R - L;
  const ink = '#0a0a0a', paper = '#fafaf8', lemon = '#ffd500', gray = '#585855', line = '#c7c7c2';
  const sans = '"Helvetica Neue", Arial, "PingFang SC", "Microsoft YaHei", sans-serif';
  const mono = 'Menlo, Consolas, "PingFang SC", monospace';
  const titles = ['年度数据汇总', '年度即刻作息', '年度即刻互动关系', '年度即刻MBTI', '年度即刻板块兴趣雷达图', '年度变化（对比前一年）', '年度即刻关键词', '年度最佳文字', '年度最佳图片'];
  window.yearbookCardTitles=Object.freeze(titles);
  const slugs = ['OVERVIEW','DAILY RHYTHM','SOCIAL CONNECTIONS','EXPRESSION TYPE','INTEREST RADAR','YEAR ON YEAR','WORD INDEX','IN WORDS','IN PICTURES'];
  const valid = n => Number.isFinite(n) && n >= 0;
  const fmt = n => valid(n) ? n.toLocaleString('zh-CN') : '—';
  const id = n => String(n).padStart(2,'0');
  const str = s => typeof s === 'string' ? s.trim() : '';
  const total = p => p && [p.likes,p.comments,p.reposts].every(valid) ? p.likes+p.comments+p.reposts : null;
  const segmenter = typeof Intl.Segmenter === 'function' ? new Intl.Segmenter('zh', {granularity:'grapheme'}) : null;
  function* glyphs(s) { if (segmenter) for (const part of segmenter.segment(s)) yield part.segment; else yield* s; }
  function drawAnnualCard(canvas, report, index, assets = {}) {
    if (!Number.isInteger(index) || index < 0 || index >= titles.length) throw new RangeError('无效的年鉴卡片编号');
    // Reset the bitmap and context state, including transforms left by a prior caller.
    canvas.width = W; canvas.height = H;
    const c = canvas.getContext('2d'), r = report || {}, year = valid(r.year) && r.year > 0 ? String(r.year) : '—';
    const cover = index === 0, cardCount = titles.length;
    c.textBaseline = 'alphabetic';
    function box(x,y,w,h,color) { c.fillStyle=color; c.fillRect(x,y,w,h); }
    function rule(y,x=L,w=BODY,color=line) { box(x,y,w,2,color); }
    function font(size,weight=400,family=sans) { c.font=`${weight} ${size}px ${family}`; }
    function width(s) { return c.measureText(s).width; }
    function ellipsis(s,w) {
      if (width(s)<=w) return s;
      let out=''; for(const ch of glyphs(s)) { if(width(out+ch+'…')>w) break; out+=ch; } return out+'…';
    }
    function text(s,x,y,size,w=BODY,color=ink,weight=400,family=sans,align='left') {
      font(size,weight,family); c.textAlign=align; c.fillStyle=color;
      c.fillText(ellipsis(String(s).replace(/\s+/g,' ').trim(),w),x,y);
    }
    function fit(s,x,y,max,min,w,color=ink,align='left') {
      s=String(s); let size=max; font(size,300);
      while(size>min && width(s)>w) { size=Math.max(min,size-4); font(size,300); }
      text(s,x,y,size,w,color,300,sans,align);
    }
    function meta(s,x,y,w=BODY,color=gray,align='left') { text(s,x,y,24,w,color,500,mono,align); }
    function paragraph(s,x,y,w,size,leading,maxLines,color=ink) {
      font(size); const lines=[]; let row='', truncated=false;
      for (const ch of glyphs(str(s).replace(/\r\n?/g,'\n'))) {
        if(ch==='\n' || (row && width(row+ch)>w)) {
          lines.push(row); row=''; if(lines.length===maxLines) { truncated=true; break; }
          if(ch==='\n') continue;
        }
        row+=ch;
      }
      if(!truncated && row) lines.push(row);
      lines.forEach((s,i)=>text(truncated && i===lines.length-1 ? s+'…' : s,x,y+i*leading,size,w,color));
    }
    function heading() {
      box(0,0,W,H,paper); box(0,0,W,cover?340:112,cover?lemon:ink);
      const on=cover?ink:paper;
      text('即刻年鉴',L,73,38,200,on,550); meta('JIKE  /  YEARBOOK',275,69,395,on);
      const edition=year==='—'?'年份未记录':`${year}年`;
      text(`${r.source==='demo'?'示例 · ':''}${edition}`,R,72,32,345,on,500,sans,'right');
      meta(slugs[index],L,179,BODY,cover?ink:gray);
      fit(titles[index],L,295,104,68,BODY);
    }
    function imageContain(im,x,y,w,h) {
      if(!im || !im.naturalWidth || !im.naturalHeight) return false;
      const scale=Math.min(w/im.naturalWidth,h/im.naturalHeight), iw=im.naturalWidth*scale, ih=im.naturalHeight*scale;
      try { c.drawImage(im,x+(w-iw)/2,y+(h-ih)/2,iw,ih); return true; } catch { return false; }
    }
    function footer() {
      box(0,1240,W,200,'#fff'); rule(1240,0,W,ink);
      // Colophon: pagination is deliberately separated from the edition year.
      for(let i=0;i<cardCount;i++) {
        const current=i===index;
        box(L+i*19,1285-(current?10:2),14,current?15:4,current?ink:'#bdbdb6');
      }
      text(`第 ${index+1} 张 · 共 ${cardCount} 张`,L+cardCount*19+18,1294,27,360,gray,500);
      text(str(r.name)||str(r.username)||'昵称未提供',L,1375,54,580);
      // QR pixels must come from the report's profile QR, never the login flow.
      const qr=assets?.qr, u=str(r.username), url=str(r.profileURL);
      const safe=/^[A-Za-z0-9_~-][A-Za-z0-9._~-]{0,127}$/.test(u) && url===`https://web.okjike.com/u/${u}`;
      c.imageSmoothingEnabled=false;
      const shown=safe && qr && r.qr && [qr.src,qr.getAttribute?.('src')].includes(r.qr) && imageContain(qr,866,1269,140,140);
      c.imageSmoothingEnabled=true;
      text(shown?'个人主页':'主页码缺失',837,1347,26,190,gray,500,sans,'right');
    }
    function stats(p,y,items) {
      const cell=BODY/items.length;
      items.forEach(([key,label],i)=>{const x=L+cell*i;rule(y,x,cell-18);text(label,x,y+53,30,cell-22,gray);fit(fmt(p?.[key]),x,y+149,84,36,cell-20);});
    }
    function empty(title,detail) {
      rule(380); text('档案注记',L,453,32,BODY,gray);
      fit(title,L,695,84,40,BODY); paragraph(detail,L,801,BODY,37,60,4,gray);
    }
    function postMeta(p,y) {
      meta(str(p.date)||'日期未记录',L,y,365);text(str(p.topic)||'未标注圈子',R,y,28,558,gray,400,sans,'right');
    }
    function overview() {
      text('发布动态  /  条',L,422,34);fit(fmt(r.posts),L,626,208,70,BODY);
      stats(r,682,[['days','活跃天数'],['chars','记录字数']]);
      rule(865);text('全年动态日历',L,930,36);meta('一格一天',R,928,220,gray,'right');
      const daily=r.dailyPosts;
      if(!Array.isArray(daily)||!daily.length){meta('暂无逐日记录',L,1080);return;}
      // UTC here lays out civil dates only; the API has already bucketed posts in local time.
      const first=Date.UTC(r.year,0,1),offset=new Date(first).getUTCDay();
      const step=Math.min(17,(BODY-45)/Math.ceil((offset+daily.length)/7)),side=step-3,left=L+45,top=1005;
      const colors=['#e3e3de','#fff0a3',lemon,'#b48200',ink];
      daily.forEach((n,d)=>{const slot=d+offset,col=Math.floor(slot/7),row=slot%7;
        const date=new Date(first+d*86400000);
        if(date.getUTCDate()===1)text(`${date.getUTCMonth()+1}月`,left+col*step,985,19,57,gray);
        box(left+col*step,top+row*step,side,side,colors[n===0?0:n===1?1:n<=3?2:n<=6?3:4]);
      });
      [[1,'一'],[3,'三'],[5,'五']].forEach(([row,day])=>text(day,L,top+(row+1)*step-3,19,40,gray));
      text('每日动态数',L,1191,24,180,gray);
      ['0','1','2–3','4–6','7+'].forEach((v,i)=>{const x=L+225+i*138;box(x,1172,20,20,colors[i]);meta(v,x+31,1191,86,gray)});
    }
    const interactions=[['likes','喜欢'],['comments','评论'],['reposts','转发']];
    function rhythm() {
      const hours=r.hours||[],peak=Math.max(0,...hours);
      if(!peak)return empty('暂无作息记录','所选年度没有可按发帖小时统计的动态。');
      const peaks=hours.map((n,i)=>n===peak?i:-1).filter(i=>i>=0);
      box(L,375,BODY,330,lemon);text(peaks.length===1?'最常发帖的一小时':'并列高峰中的首个时段',L+36,450,32);
      fit(`${id(peaks[0])}:00`,L+30,638,176,90,680);text(`${fmt(peak)} 条`,R-36,635,48,235,ink,400,sans,'right');
      meta('一天之中   /   24 小时发帖分布',L,801);const step=BODY/24;
      hours.forEach((n,i)=>{const h=210*n/peak;box(L+i*step,1080-h,step-6,h,n===peak?lemon:ink);if(i%4===0||i===23)meta(id(i),L+i*step,1120,50)});
      rule(1080);meta('仅统计带具体时间的动态；发帖不等同于在线或睡眠。',L,1190);
    }
    function relationships() {
      const people=Array.isArray(r.partners)?r.partners:[];
      if(!people.length)return empty('暂无可识别的互动对象','本年档案未记录可识别的提及或转发对象。点赞和评论总数不包含对方的身份。');
      const first=people[0];box(L,375,BODY,302,ink);text('主动联系最多的即友',L+35,449,32,BODY-70,paper);fit(first.name,L+33,574,90,42,BODY-66,lemon);text(`提及 ${fmt(first.mentions)} 次　 /　 转发 ${fmt(first.reposts)} 次`,L+36,637,32,BODY-72,paper);
      meta('互动对象',L,757);meta('提及',772,757,140,gray,'right');meta('转发',R,757,140,gray,'right');
      people.slice(0,4).forEach((p,i)=>{const y=787+i*87;rule(y);meta(id(i+1),L,y+54,62);text(p.name,L+77,y+57,35,515);text(fmt(p.mentions),772,y+57,39,142,ink,400,sans,'right');text(fmt(p.reposts),R,y+57,39,142,ink,400,sans,'right')});
      meta('仅统计本人的提及和转发，不推断谁给你点过赞。',L,1190);
    }
    function personality() {
      const m=r.mbti||{},code=str(m.code);box(L,375,BODY,354,ink);
      text('年度表达类型',L+42,444,30,BODY-84,paper);
      fit(code||'样本不足',L+42,620,158,64,BODY-84,lemon);
      text(code ? str(m.label) : '暂无可判定的表达类型',L+42,691,36,BODY-84,paper);
      const reasons=Array.isArray(m.reasons)?m.reasons.filter(v=>str(v)).slice(0,4):[];
      reasons.forEach((v,i)=>{const y=774+i*89;rule(y);meta(id(i+1),L,y+48,76);paragraph(v,L+94,y+35,BODY-94,28,36,2);});
      meta('趣味标签仅描述档案中的表达行为，不是心理测评。',L,1188);
    }
    function polygon(points,stroke,fill,weight=2) {c.beginPath();points.forEach(([x,y],i)=>i?c.lineTo(x,y):c.moveTo(x,y));c.closePath();if(fill){c.fillStyle=fill;c.fill();}c.strokeStyle=stroke;c.lineWidth=weight;c.stroke();}
    function radar() {
      const list=(Array.isArray(r.circles)?r.circles:[]).filter(i=>str(i?.name)&&valid(i.count)&&i.count>0).sort((a,b)=>b.count-a.count).slice(0,6);
      if(!list.length)return empty('暂无圈子记录','本年没有带圈子信息的动态，无法绘制兴趣分布。');
      const max=list[0].count;meta('按圈子动态数排列  /  最多六项',L,385);
      if(list.length>=3) {
        const point=(i,rad)=>[L+235+rad*Math.sin(2*Math.PI*i/list.length),688-rad*Math.cos(2*Math.PI*i/list.length)];
        [0.25,0.5,0.75,1].forEach(v=>polygon(list.map((_,i)=>point(i,170*v)),line));
        polygon(list.map((p,i)=>point(i,170*p.count/max)),ink,lemon,3);
        list.forEach((_,i)=>{const [x,y]=point(i,209);meta(id(i+1),x,y+9,55,ink,'center');});
        list.forEach((p,i)=>{const x=L+494,y=467+i*90;rule(y,x,BODY-494);meta(id(i+1),x,y+49,60);text(p.name,x+64,y+49,30,246);text(fmt(p.count),R,y+49,30,134,gray,400,sans,'right');});
      } else list.forEach((p,i)=>{const y=455+170*i;meta(id(i+1),L,y+44,80);text(p.name,L+90,y+49,43,580);text(fmt(p.count)+' 条',R,y+49,39,208,ink,400,sans,'right');box(L,y+84,BODY*p.count/max,32,i===0?lemon:ink);});
      rule(1020);text('最多记录的圈子',L,1080,32,BODY,gray);fit(list[0].name,L,1184,83,45,BODY);
    }
    function comparison() {
      const prev=r.previous, prevYear=year==='—'?'上年':String(r.year-1);
      meta(prev?'按相邻自然年比较  /  绝对变化量':'上年档案缺失，仅列出本年记录。',L,392);
      const xs=[L,535,795,R]; ['指标',prevYear,year,'差值'].forEach((s,i)=>meta(s,xs[i],487,i?185:280,gray,i?'right':'left'));
      [['posts','发布动态'],['days','活跃天数'],...interactions].forEach(([k,v],i)=>{const y=528+i*124;rule(y);
        text(v,L,y+81,38,270);const a=r[k],b=prev?.[k],d=valid(a)&&valid(b)?a-b:null;
        [fmt(b),fmt(a),d===null?'—':(d>0?'+':d<0?'−':'')+fmt(Math.abs(d))].forEach((s,j)=>fit(s,xs[j+1],y+82,49,25,j===2?197:218,j===0?gray:ink,'right'));});
      meta(prev?'差值 = 本年 − 上年。':'未收录不等于零，不计算差值。',L,1190);
    }
    function keywords() {
      const list=(Array.isArray(r.keywords)?r.keywords:[]).filter(k=>str(k?.word)&&valid(k.count)&&k.count>0).sort((a,b)=>b.count-a.count).slice(0,9);
      if(!list.length)return empty('暂无可展示的词','本年档案没有提取到关键词。');
      const top=list[0];box(L,375,BODY,320,lemon);meta('01   /   首位关键词',L+38,448,BODY-76,ink);fit(top.word,L+38,585,115,46,BODY-76);text(`${fmt(top.count)} 次`,L+38,657,38,BODY-76);
      list.slice(1).forEach((k,i)=>{const col=i%2,row=Math.floor(i/2),x=L+col*491,y=747+row*107;rule(y,x,461);meta(id(i+2),x,y+58,52);text(k.word,x+63,y+60,35,240);text(fmt(k.count)+' 次',x+461,y+59,26,141,gray,400,sans,'right');});
      meta(`词频索引   /   展示 ${list.length} 项`,L,1190);
    }
    function bestText() {
      const p=r.bestText;if(!p || !str(p.content))return empty('暂无入选文字','本年档案中没有符合条件的纯文字原创动态。');
      postMeta(p,382);box(L,439,86,10,lemon);text('“',L-2,582,146,120,ink,300);
      paragraph(p.content,L,635,BODY,52,75,7);rule(1150);meta('互动最多的纯文字原创',L,1201,278);text(`喜欢 ${fmt(p.likes)}　评论 ${fmt(p.comments)}　转发 ${fmt(p.reposts)}`,R,1201,27,665,gray,400,sans,'right');
    }
    function bestImage() {
      const p=r.bestImage;if(!p)return empty('暂无入选图片','本年档案中没有带可展示配图的动态。');
      postMeta(p,380);box(L,420,BODY,605,ink);if(!imageContain(assets?.image,L,420,BODY,605)) {
        text('原图暂不可用',L+40,731,64,BODY-80,paper,300);text('保留入选动态的文字记录。',L+40,799,30,BODY-80,paper);
      }
      paragraph(str(p.content)||'这张图片没有附上文字。',L,1095,BODY,37,50,2);
      meta(`喜欢 ${fmt(p.likes)}　评论 ${fmt(p.comments)}　转发 ${fmt(p.reposts)}`,L,1202);
    }
    heading(); [overview,rhythm,relationships,personality,radar,comparison,keywords,bestText,bestImage][index]();footer();
  }
  window.drawAnnualCard=drawAnnualCard;
})();

// Standalone SVG. All numbers come from this year’s topic counts.
(()=>{
  const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&apos;'}[c]));
  function select(r){const all=(r.circles||[]).filter(c=>c.name&&Number.isSafeInteger(c.count)&&c.count>0).slice().sort((a,b)=>b.count-a.count||a.name.localeCompare(b.name,'zh'));
    const total=all.reduce((v,c)=>v+c.count,0), min=Math.max(2,Math.ceil(total*.025));
    const major=all.filter(c=>c.count>=min).slice(0,6);if(!major.length&&all.length)major.push(all[0]);
    return {all,major,total,visits:major.reduce((v,c)=>v+c.count,0)};
  }
  const navy='#27446c', sky='#31b4e6';
  const gradient=(id,a,b)=>`<linearGradient id="town-${id}" x2="0" y2="1"><stop stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient>`;
  const defs=`<defs>
    ${gradient('sun','#ffdf49','#fff9e8')}
    ${gradient('lot','#fff6ce','#fffefa')}
    ${gradient('sea','#71cde9','#45b3d9')}
    ${gradient('blue','#65d4ff','#3399e9')}
    ${gradient('orange','#ffb055','#f3683b')}
    ${gradient('cap','#ffea56','#ffb617')}
    <filter id="town-shadow" x="-40%" y="-40%" width="180%" height="200%">
      <feDropShadow dx="0" dy="12" stdDeviation="13" flood-color="#7b693a" flood-opacity=".18"/>
    </filter>
    <filter id="town-float" x="-60%" y="-60%" width="220%" height="240%">
      <feDropShadow dx="0" dy="7" stdDeviation="5" flood-color="#3f6072" flood-opacity=".18"/>
    </filter>
  </defs>`;
  const text=(x,y,value,size,color=navy,weight=600,anchor='middle')=>
    `<text x="${x}" y="${y}" fill="${color}" font-size="${size}" font-weight="${weight}" text-anchor="${anchor}">${esc(value)}</text>`;
  function label(x,y,value,w,size,color,anchor){
    let chars=Array.from(String(value||'').trim().replace(/\s+/g,' ').slice(0,80));
    const units=s=>s.reduce((n,c)=>n+(/[a-z0-9 ]/i.test(c)?.72:1),0);
    const limit=w/26;
    if(units(chars)>limit){
      chars=chars.slice(0,Math.ceil(limit/.72));
      while(units(chars)>limit-1)chars.pop();
      chars.push('…');
    }
    return text(x,y,chars.join(''),Math.min(size,Math.floor(w/Math.max(1,units(chars)))),color,650,anchor);
  }
  // Original miniature landmarks, drawn around a common 100-unit square.
  const icons={
    shop:`<rect x="-42" y="-24" width="84" height="66" rx="7" fill="#ebb76c"/><rect x="-36" y="-14" width="72" height="50" rx="3" fill="#9ae1ff"/><path d="M-15 34L10 0h12L-3 34" fill="white" opacity=".53"/><rect x="-36" y="-45" width="72" height="23" rx="5" fill="white"/>${text(0,-28,'SHOP',17,'#419dce',900)}
      ${Array.from({length:5},(_,i)=>`<path d="M${-40+i*16} -22 h16 L${-30+i*20} 0 v4 a10 10 0 0 1-20 0 V0Z" fill="${i%2?'#fffcf1':'url(#town-cap)'}"/>`).join('')}`,
    cafe:`<ellipse cy="34" rx="49" ry="9" fill="#c89062"/><path d="M25-14h12q25 0 12 23q-5 8-21 8" fill="none" stroke="#be835b" stroke-width="9"/><path d="M-40-18H35Q35 33 8 33H-12Q-40 32-40-18" fill="#d49a69"/><ellipse cx="-2" cy="-18" rx="38" ry="12" fill="#fff"/><ellipse cx="-2" cy="-17" rx="32" ry="8" fill="#88533c"/><path d="M-15-17q4-7 13-2q12-6 15 1l-15 6Z" fill="#ffedc4"/><path d="M-17-34q-6-5 0-13M4-34q-6-5 0-13" stroke="#b48269" stroke-width="4" fill="none"/>`,
    portrait:`<g transform="rotate(-12)"><rect x="-41" y="-41" width="74" height="85" rx="6" fill="#ffb448"/></g>
      <g transform="rotate(9)"><rect x="-29" y="-45" width="75" height="90" rx="6" fill="white"/>
      <rect x="-22" y="-38" width="61" height="60" rx="3" fill="#ffd0b3"/>
      <circle cx="8" cy="-14" r="18" fill="#524368"/><path d="M-17 22Q-11-7 8-5Q28-7 33 22" fill="#8979df"/>
      <circle cx="8" cy="-12" r="12" fill="#ffe2bf"/><path d="M-6-10Q-7-32 10-28Q23-26 22-13L11-20Q6-12-6-10" fill="#524368"/>
      <path d="M-4 34h26" stroke="#ffad7e" stroke-width="4"/></g>`,
    phone:`<g transform="rotate(-9)"><rect x="-32" y="-48" width="64" height="96" rx="12" fill="#354768"/>
      <rect x="-27" y="-42" width="54" height="83" rx="8" fill="url(#town-blue)"/>
      <circle cx="9" cy="-20" r="9" fill="#ffdf56"/><path d="M-27 6L-9-16 11 7 27-5V27H-27Z" fill="#338a88"/>
      <path d="M-27 13L-5 0 10 8 27-8V29H-27Z" fill="#8fdb94"/>
      <path d="M-27 24H27V34Q27 41 20 41H-20Q-27 41-27 34Z" fill="white"/>
      <path d="M-7-40H7M-6 33H6" stroke="#354768" stroke-width="5"/></g>
      <path d="M38-43L41-33 51-30 41-27 38-17 35-27 25-30 35-33Z" fill="#ffbd26"/>`,
    camera:`<rect x="-49" y="-29" width="98" height="68" rx="14" fill="#374b67"/><path d="M-48-7v-9q0-13 13-13h10l7-12h35l7 12h12q12 0 12 13v9" fill="#92b8d0"/><circle r="29" cy="5" fill="#f9ffff"/><circle r="22" cy="5" fill="#264465"/><circle r="15" cy="5" fill="#4889ab"/><circle cx="-6" cy="-2" r="6" fill="#bfefff"/><circle cx="34" cy="-19" r="5" fill="#ffcd47"/>`,
    book:`<path d="M-48-30H48V40H8Q0 49-8 40H-48Z" fill="url(#town-orange)"/><path d="M-42-37Q-17-42 0-32Q17-42 42-37V30Q18 25 0 35Q-18 25-42 30Z" fill="white"/><path d="M0-32V34M-32-18l21 3m-21 10 21 3m-21 10 21 3M10-15l21-3M10-2l21-3M10 11l21-3" stroke="#d8e0e9" stroke-width="4"/><path d="M18-38v29l7-6 7 6v-30" fill="#ffac43"/>`,
    bot:`<ellipse cy="39" rx="47" ry="9" fill="#b6c7cb"/><rect x="-40" y="-38" width="80" height="77" rx="20" fill="url(#town-orange)" stroke="#fff" stroke-width="5"/><path d="M0-13V-22M-25 2h50" stroke="white" stroke-width="5"/><rect x="-19" y="-12" width="38" height="29" rx="7" fill="#fb7943" stroke="white" stroke-width="5"/><path d="M-7 0v6M7 0v6" stroke="white" stroke-width="5"/>`,
    talk:`<path d="M-45-37H45V22H0L-18 41V22H-45Z" fill="url(#town-blue)" stroke="url(#town-blue)" stroke-width="6" stroke-linejoin="round"/>${[-22,0,22].map(x=>`<circle cx="${x}" cy="-7" r="6" fill="#fff"/>`).join('')}`,
    sport:`<circle r="46" fill="#7389ee"/><circle cx="7" cy="-27" r="7" fill="white"/><path d="M-23-5l10-12 15 4 13 13 12-7M1-12L-8 4 8 13 1 30M-7 4l-10 10h-13" fill="none" stroke="white" stroke-width="7" stroke-linejoin="round"/>`,
    music:`<circle r="45" fill="#495787"/><circle r="33" fill="none" stroke="#7586af" stroke-width="2"/><path d="M-12 16v-35l32-7v36" fill="none" stroke="#ffdd58" stroke-width="7"/><g fill="#ffdd58"><ellipse cx="-19" cy="16" rx="11" ry="8"/><ellipse cx="13" cy="10" rx="11" ry="8"/></g>`,
    heart:`<path d="M0 41L-37 5C-69-31-24-58 0-29C24-58 69-31 37 5Z" fill="#ff806d"/><path d="M-34-14q0-10 10-11" fill="none" stroke="#ffdbbd" stroke-width="6"/>`,
    travel:`<rect x="-19" y="-43" width="38" height="20" rx="6" fill="none" stroke="#765541" stroke-width="7"/><rect x="-46" y="-30" width="92" height="70" rx="13" fill="url(#town-cap)"/><path d="M-25-30V40M25-30V40" stroke="#c88143" stroke-width="8"/><path d="M-10-8l21-6 5 20-21 6Z" fill="#fff"/>`
  };
  const subjects=[[/咖啡|coffee/i,'cafe'],[/手机摄影|手机拍/,'phone'],[/写真|人像/,'portrait'],[/摄影|拍|镜头|胶片|照片|影像/,'camera'],[/读书|书|文学|写作/,'book'],[/AI|科技|编程|开发|产品|智能/i,'bot'],[/运动|跑|健身|球/,'sport'],[/音乐|歌|播客/,'music'],[/旅行|城市|旅游|户外/,'travel'],[/买|卖|好物|美食|吃/,'shop'],[/爱|情感|恋|猫|狗/,'heart'],[/吐槽|笑|聊天|日常|想法/,'talk']];
  const fallback=['shop','talk','heart','travel','book','music'];

  // Shared boundaries keep white streets continuous between adjacent blocks.
  const lots=[
    [349,410,'M113 344L245 251L502 276L560 423L502 569L212 546Z'],
    [738,447,'M502 276L802 295L943 413L890 595L672 620L502 569L560 423Z'],
    [331,704,'M212 546L502 569L554 718L478 876L153 838L88 686Z'],
    [735,747,'M502 569L672 620L890 595L991 760L889 893L638 910L478 876L554 718Z'],
    [327,1002,'M153 838L478 876L534 1050L411 1191L157 1136L81 997Z'],
    [717,1047,'M478 876L638 910L889 893L962 1081L817 1198L620 1218L411 1191L534 1050Z']
  ];
  const slots=[[],[2],[2,3],[0,3,4],[0,1,2,3],[0,1,2,3,4],[0,1,2,3,4,5]];
  function district(c,i,n){
    const [x,y]=lots[slots[n][i]];
    const kind=subjects.find(([re])=>re.test(c.name))?.[1]||fallback[i];
    const w=142+Math.max(0,String(c.count).length-2)*20;
    return `<g transform="translate(${x} ${y})" data-landmark="${kind}">
      <title>${esc(c.name)} · ${c.count} 次到访</title>
      <g filter="url(#town-float)" fill="${sky}">
        <rect x="${-w/2}" y="-112" width="${w}" height="69" rx="35"/>
        <path d="M-17-45L-6-34Q0-28 6-34L17-45Z"/>
        <circle cx="${30-w/2}" cy="-78" r="21" fill="#ffefad"/>
        ${text(30-w/2,-70,'0'+(i+1),21,navy,750)}
        ${text(24,-66,c.count,37,'white',700)}
      </g>
      <g transform="translate(0 30)" stroke-linecap="round" filter="url(#town-float)">${icons[kind]}</g>
      ${label(0,121,c.name,316,34,'#796f56')}
    </g>`;
  }
  const streets=`<g fill="none" stroke="white" stroke-width="13" stroke-linejoin="round">
    <path d="M-10 393L113 344L81 196L175 0M245 251L367 0M502 276L542 125L911 155L1085 89M802 295L911 155L876-20M943 413L1090 363M890 595L1090 566M991 760L1100 805M889 893L1090 955M962 1081L1017 1257M817 1198L841 1333M620 1218L531 1370M411 1191L277 1319L324 1380M157 1136L-5 1240M81 997L-5 969M153 838L0 805M88 686L-10 713M212 546L-10 575"/>
    ${lots.map(([, ,d])=>`<path d="${d}"/>`).join('')}
  </g>`;
  const mascot=`<g transform="translate(908 143)">
    <circle r="73" fill="#ffefc4" stroke="#fff" stroke-width="4"/>
    <g stroke="#364761" stroke-width="3.5" stroke-linejoin="round">
      <path d="M-12 43v10m23-11 3 11"/>
      <path d="M-28-7C-19-49 31-51 33-7Q35 22 48 28Q24 51-7 46Q-49 37-28-7Z" fill="white"/>
      <path d="M3 13Q19 12 27 31Q0 40-1 20" fill="#e9f1ff"/>
      <path d="M-26-6L-50 1L-26 7Z" fill="#ffb71c"/>
      <path d="M-40-23L-24-25Q4-73 28-22L37-17Z" fill="url(#town-cap)"/>
    </g>
    <circle cx="-14" cy="-5" r="4" fill="#364761"/><ellipse cx="-9" cy="6" rx="7" ry="4" fill="#ffb29e"/>
    <path d="M-29 10Q-1 21 35 5L38 15Q5 32-31 19Z" fill="#36b7ec"/>
  </g>`;
  const coast=`<path d="M-15 1320H210Q236 1320 253 1304L296 1265Q312 1250 337 1250H610Q639 1250 661 1264L705 1294Q729 1309 753 1309H926Q955 1309 978 1284L1095 1165V1550H-15Z" fill="url(#town-sea)" stroke="#a2e6f5" stroke-width="15"/>
    <g transform="translate(901 1408)" stroke-linejoin="round">
      <ellipse cy="40" rx="87" ry="8" fill="#299dc7" opacity=".5"/>
      <path d="M-76 5H75L46 35H-44Z" fill="#fff"/><path d="M-6-100V4" stroke="#41647a" stroke-width="5"/>
      <path d="M-14-89V-6H-68Z" fill="#fff"/><path d="M3-77Q50-50 60-6H3Z" fill="#ffdb42"/>
      <path d="M-4-102l40 10-40 9" fill="#ff8263"/>
    </g>
    <path d="M68 1484q18-10 36 0t36 0m610-119q16-9 32 0t32 0m160 105q16-9 32 0t32 0" stroke="#b9effa" fill="none" stroke-width="5" stroke-linecap="round"/>`;
  function render(r){
    const {all,major,total,visits}=select(r);
    const year=String(r.year);
    const header=major.length?`${year} 年，你在 ${all.length} 个圈子留下了 ${total} 条动态`:'这一年还没有带圈子的发帖记录';
    const summary=major.length?`图中 ${major.length} 处地标，共到访 ${visits} 次`:'下一次发帖，点亮第一处地标';
    return `<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="1520" viewBox="0 0 1080 1520" role="img" font-family="Helvetica Neue,Arial,PingFang SC,Microsoft YaHei,sans-serif">
      <title>${esc(year)}即刻镇旅行地图</title><desc>黄色圆标是圈子排名，蓝色气泡里的数字是发帖次数。街区为示意图。</desc>
      ${defs}<rect width="1080" height="1520" fill="#fcf7e9"/>
      <path d="M0 822Q60 845 65 914T0 953M1080 452Q980 425 966 495T1080 549" fill="#d6f0f7"/>
      <path d="M0 550L100 536Q80 430 0 460M1080 810Q976 836 1030 911L1080 921M0 1195L85 1145Q54 1047 0 1040" fill="#e3efd7"/>
      ${streets}<rect width="1080" height="354" fill="url(#town-sun)"/>
      <g stroke="white" stroke-width="11" stroke-linejoin="round" filter="url(#town-shadow)">
        ${slots[major.length].map(i=>`<path d="${lots[i][2]}" fill="url(#town-lot)"/>`).join('')}
      </g>
      <rect x="49" y="45" width="982" height="188" rx="43" fill="white" fill-opacity=".72" stroke="#fff" stroke-width="3" filter="url(#town-shadow)"/>
      ${text(94,93,year+' 即刻镇旅行地图'+(r.source==='demo'?'  ·  示例':''),26,'#8b712f',650,'start')}
      ${label(94,155,'Hi, '+(r.name||'即友'),705,56,navy,'start')}
      ${text(94,204,header,29,'#637894',500,'start')}${mascot}
      ${major.map((c,i)=>district(c,i,major.length)).join('')}
      ${coast}
      <rect x="64" y="1340" width="626" height="116" rx="29" fill="#eefbff"/>
      <path d="M684 1382l25 23-25 7Z" fill="#eefbff"/>
      ${text(101,1390,summary,34,navy,650,'start')}
      ${text(101,1431,'按发帖量排名，每条圈子动态算一次到访',25,'#50718e',500,'start')}
    </svg>`;
  }
  window.selectTownDistricts=select;
  window.renderTownMap=render;
})();

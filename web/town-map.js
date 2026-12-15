// An oblique, illustrated town plan. Ground, roads, facades and bridges all
// share the same projection; draw freestanding objects from back to front.
(()=>{
  const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&apos;'}[c]));
  const ink='#293e3a', paper='#f6f1e5', serif="'Songti SC','STSong','Noto Serif CJK SC',serif";
  const text=(x,y,s,n,attrs='')=>`<text x="${x}" y="${y}" font-size="${n}" ${attrs}>${esc(s)}</text>`;
  function select(r){const all=(r.circles||[]).filter(c=>c.name&&Number.isSafeInteger(c.count)&&c.count>0).slice().sort((a,b)=>b.count-a.count||a.name.localeCompare(b.name,'zh'));
    const total=all.reduce((v,c)=>v+c.count,0), min=Math.max(2,Math.ceil(total*.025));
    const major=all.filter(c=>c.count>=min).slice(0,6);if(!major.length&&all.length)major.push(all[0]);
    return {all,major,total,visits:major.reduce((v,c)=>v+c.count,0)};
  }
  // Matching depends on subject, never on rank or which buildings were used earlier.
  const places=[
    [/咖啡|coffee/i,'cafe','咖啡馆','COFFEE'],[/健身|撸铁|力量|gym/i,'gym','健身房','GYM'],
    [/写真|人像/,'studio','写真馆','STUDIO'],[/手机摄影|手机拍/,'camera','相机店','CAMERA'],
    [/摄影|拍照|拍张照|胶片/,'gallery','摄影展馆','GALLERY'],[/AI|科技|开发|编程|产品/i,'lab','科技实验室','LAB'],
    [/读书|文学|书店|写作/,'books','书店','BOOKS'],[/电影|影视/,'cinema','电影院','CINEMA'],
    [/美食|食堂|烹饪|吃饭/,'diner','小餐馆','BISTRO'],[/音乐|唱片/,'music','唱片店','RECORDS'],
    [/运动|跑步|球/,'sports','运动馆','SPORT']
  ];
  const landmark=n=>places.find(([re])=>re.test(n))||[null,'hall','活动会馆','CLUB'];
  const rect=(x,y,w,h,fill,rx=0)=>`<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="${rx}" fill="${fill}"/>`;
  const path=(d,fill,attr='')=>`<path d="${d}" fill="${fill}" ${attr}/>`;
  // Architectural miniatures share a light direction, not a storefront template.
  const materials=`<linearGradient id="jk-glass" x2="1" y2="1"><stop stop-color="#dce7dc"/><stop offset=".38" stop-color="#91b0ad"/><stop offset=".4" stop-color="#729591"/><stop offset="1" stop-color="#405b59"/></linearGradient><linearGradient id="jk-zinc" x2="0" y2="1"><stop stop-color="#63777c"/><stop offset=".32" stop-color="#b0bfc0"/><stop offset=".55" stop-color="#94a7aa"/><stop offset="1" stop-color="#526668"/></linearGradient><pattern id="jk-brick" width="13" height="7" patternUnits="userSpaceOnUse"><rect width="13" height="7" fill="#b67b64"/><path d="M0 0h13M0 3.5h13m-6.5 0V0M0 7V3.5" fill="none" stroke="#dfb69b" stroke-width=".65"/></pattern><pattern id="jk-tile" width="7" height="5" patternUnits="userSpaceOnUse" patternTransform="skewX(-22)"><rect width="7" height="5" fill="#936653"/><path d="M0 5V1q3.5 2 7 0" fill="none" stroke="#bf9480" stroke-width="1"/></pattern>`;
  const pen=(d,col,w=1)=>path(d,'none',`stroke="${col}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round"`);
  const repeat=(n,f)=>Array.from({length:n},(_,i)=>f(i)).join('');
  const glass='url(#jk-glass)',zinc='url(#jk-zinc)',brick='url(#jk-brick)',tile='url(#jk-tile)';
  function sash(x,y,w,h){return rect(x,y,w,h,'#e6deca')+rect(x+1.4,y+1.4,w-2.8,h-2.8,glass)+pen(`M${x+w/2} ${y+1}v${h-2}M${x+1} ${y+h*.4}h${w-2}`,'#e1ddc9',1.4)}
  function inscription(x,y,label,size,color){return text(x,y,label,size,`text-anchor="middle" fill="${color}" font-family="Georgia,serif" font-weight="bold" letter-spacing="1.2"`)}
  function shop(kind,sign){
    const foot=path('M-82 4l31 13h123l32-18-39-10z','#84907a','opacity=".35"');
    if(kind==='cafe')return foot+
      rect(-55,-77,94,77,brick)+path('M39-77l28-15v79L39 0z','#916653')+
      path('M-61-77l20-18h89l-8 19z',tile)+path('M39-76l9-19 23 4-4 15z','#725848')+
      rect(-34,-103,10,16,'#965f4d')+rect(-36,-106,14,4,'#ded0b1')+
      repeat(3,i=>sash(-46+i*28,-70,18,23))+rect(-55,-37,94,37,'#395a4c')+
      sash(-50,-29,25,25)+sash(-21,-29,25,25)+sash(11,-29,18,29)+
      repeat(11,i=>path(`M${-55+i*8.5} -44h8.5l-6 15h-8.5z`,i%2?'#ae5d47':'#f4e4bd'))+
      pen('M45-42h21v10','#4e5142',2)+rect(53,-34,25,17,'#eddbb5',2)+inscription(65,-22,'CAFÉ',7,ink)+
      repeat(2,i=>`<g transform="translate(${-68+i*27} ${5+i*3})">${pen('M0-4v10m-8 1v4m16-4v4','#65533f',1.6)}<ellipse cy="-5" rx="9" ry="3.5" fill="#a3784d"/><ellipse cx="-9" cy="3" rx="4" ry="2" fill="#7b7159"/></g>`);
    if(kind==='gym'||kind==='sports')return foot+
      path('M-82-44q78-83 158-2l25-17q-74-83-157-2z',zinc)+
      repeat(8,i=>pen(`M${-76+i*20} ${-45-40*Math.sin(Math.PI*i/8)}l24-18`,'#75898a',1.1))+
      path('M-82 1v-46q77-81 158 0V1z','#4a5e5c')+path('M76-45l25-18v49L76 1z','#394e4e')+
      path('M-76-43q72-73 146 0z',glass)+pen('M-74-44l37-22 34 22 34-22 37 22M-37-66v22m68-22v22','#dbd9c6',2)+
      rect(-78,-40,150,34,glass)+repeat(8,i=>rect(-78+i*21,-41,2,36,'#c5c5af'))+
      repeat(3,i=>`<g transform="translate(${-66+i*26} -10)">${pen('M0 0h17l3-11h4m-19 12 7-5','#354842',2.4)}</g>`)+
      rect(20,-38,38,36,'#344741')+sash(25,-26,27,25)+inscription(39,-29,'GYM',8,paper)+rect(-82,-4,158,6,'#a4a18d');
    if(kind==='studio')return foot+
      path('M-65-2v-50l35-42 33 42v50z','#e4deca')+path('M3-52l43-24v49L3-2z','#91a39c')+
      path('M-30-94l43-24 36 43L3-50z',glass)+repeat(5,i=>pen(`M${-29+i*9} ${-94-i*5}l34 42`,'#ede7d4',2))+
      path('M-59-51l29-36 27 36z',glass)+pen('M-30-85v33m-14-18h28','#f1ecda',2)+
      repeat(4,i=>sash(-59+i*15,-48,14,41))+path('M-61-1h66l-6 5h-67z','#b1ada0')+
      path('M19-18l45-24 17 6-43 24z','#c2ada0')+pen('M44-18l-7 19m8-20 9 16m-9-20v-14','#4b5049',2)+rect(39,-39,17,9,'#38423e',2);
    if(kind==='camera')return foot+
      rect(-31,-101,62,102,'#dfc7a2')+path('M31-102l30-16V-14L31 1z','#b39979')+
      path('M-36-104l33-17h69l-33 18z','#6b7569')+rect(-36,-104,70,6,'#826d55')+
      repeat(2,j=>repeat(3,i=>sash(-26+i*19,-91+j*27,13,19)))+
      rect(-33,-40,66,38,'#454537')+sash(-29,-24,33,21)+sash(10,-24,17,24)+inscription(0,-29,'OPTICS',9,paper)+
      pen('M-32-78h-18v12','#4e5146',2)+rect(-60,-68,24,41,'#8d453b',2)+text(-48,-51,'相',13,'text-anchor="middle" fill="#f5e4bd"')+text(-48,-34,'机',13,'text-anchor="middle" fill="#f5e4bd"');
    if(kind==='gallery')return foot+
      path('M-85-9l31-17 131 0 14 8-32 18H-81z','#c0beb0')+
      rect(-70,-40,112,36,'#b6b8ac')+path('M42-40l33-19v36L42-4z','#8c948a')+
      rect(-63,-35,95,28,glass)+repeat(6,i=>rect(-63+i*18,-35,2,28,'#404e48'))+
      rect(-87,-72,141,30,'#e8e5d8')+path('M54-72l36-21v32L54-42z','#acb3a7')+path('M-87-72l35-21H90L54-72z','#f2f0e6')+
      rect(-86,-46,141,4,'#a7ac9e')+repeat(5,i=>pen(`M${-80+i*28} -71v24`,'#c8cbbf',.7))+
      inscription(-20,-53,'PHOTO   GALLERY',10,ink)+rect(-82,-42,4,36,'#e6e1cf')+
      repeat(3,i=>path(`M${-42-i*3} ${-4+i*3}h67l-4 3h-67z`,'#c6c7b7'));
    if(kind==='lab')return foot+
      rect(-68,-46,94,46,'#d2d7cc')+path('M26-46l32-18v46L26 0z','#92a098')+path('M-68-46l31-18h95L26-46z','#f0efdd')+
      rect(-63,-36,83,9,glass)+rect(-63,-19,83,8,glass)+repeat(6,i=>rect(-57+14*i,-37,1.5,29,'#bccbc1'))+
      rect(-13,-85,50,34,'#c3d6d2')+path('M37-85l25-15v33L37-51z','#6c8b8c')+path('M-13-85l24-15h51L37-85z','#e1e4d8')+
      repeat(4,i=>rect(-12+i*13,-80,11,22,glass))+pen('M19-95l5-27 8 25m-11-8 9 5m-6-22v-12','#586962',1.6)+
      rect(43,-49,30,38,'#7c9896')+path('M43-49l13-8h31l-14 8z','#acb6a9')+inscription(58,-27,'LAB',10,paper);
    // Other annual topics use a relevant building family, not a renamed gym.
    const music=kind==='music',theatre=kind==='cinema',food=kind==='diner',books=kind==='books';
    let a=foot+rect(-57,-62,106,62,books?brick:food?'#d9c5a3':'#dfd8bf')+path('M49-62l24-14v64L49 0z','#a09980');
    a+=theatre?path('M-57-62v-13h18v-12h66v12h22v13z','#b98569'):food?path('M-64-62l22-24H62l-12 24z',tile):path('M-62-64l25-16H78L52-64z','#738176');
    a+=sash(-47,-38,34,32)+sash(-9,-38,17,38)+sash(15,-38,27,32)+inscription(-3,-47,sign,12,ink);
    if(music)a+='<circle cx="42" cy="-68" r="17" fill="#394540"/><circle cx="42" cy="-68" r="5" fill="#dbb56d"/>';
    if(books)a+=repeat(15,i=>rect(-44+2*i,-19+i%3,1.7,10,['#ad694f','#cfb27d','#536f61'][i%3]));
    if(theatre)a+=path('M-64-44H54l-7 10H-72z','#d2ac62');return a;
  }
  function render(r){
    const {major,total,visits}=select(r);const anchors=[[459,490],[191,337],[768,361],[193,584],[785,631],[468,710]];
    const road=(d,w)=>path(d,'none',`stroke="#baab87" stroke-width="${w+3}" stroke-linecap="round"`)+path(d,'none',`stroke="#f8edd2" stroke-width="${w}" stroke-linecap="round"`);
    let scene=rect(30,179,980,635,'#d9dfc6');
    scene+=path('M10 240Q230 130 400 227T780 200Q911 163 1045 218V163H0Z','#b6c6a6');
    const river='M634 145C565 267 649 345 602 431S533 540 602 620S710 750 608 855';
    scene+=path(river,'none','stroke="#b7c1a4" stroke-width="74"')+path(river,'none','stroke="#91b5b1" stroke-width="60"')+path(river,'none','stroke="#cce0ce" stroke-width="1.5" stroke-dasharray="13 29"');
    const roads=['M0 404Q205 391 317 368T534 348L691 387Q797 425 1045 371','M0 682Q156 645 268 614T462 565Q522 558 595 530T796 467Q891 449 1045 508','M233 162Q275 300 317 368T328 526Q279 644 381 824','M850 170Q858 290 894 377T885 545Q897 622 824 824','M328 526Q391 549 462 565T484 790'];roads.forEach(d=>scene+=road(d,14));
    let seed=8787;const rand=()=>((seed=Math.imul(seed,1664525)+1013904223>>>0)/4294967296);
    function trees(x,y){let art='';for(let j=0;j<5;j++){const dx=Math.round(rand()*48),dy=Math.round(rand()*21);art+=`<g transform="translate(${x+dx} ${y+dy})"><path d="M0 0v6" stroke="#756e53" stroke-width="2"/><ellipse cy="-7" rx="6" ry="11" fill="#738a69"/><ellipse cx="-2" cy="-9" rx="5" ry="8" fill="#9eae83"/></g>`}return art}
    for(const [x,y] of [[63,244],[353,237],[484,261],[688,216],[921,305],[80,474],[357,690],[78,750],[680,734],[932,678]])scene+=trees(x,y);
    const plaza=path('M366 526q18-17 55-22l81 19-23 26-73 4z','#d9c8a8','stroke="#bfaf91"');scene+=plaza;
    major.forEach((c,i)=>{const [x,y]=anchors[i],[,kind,name,sign]=landmark(c.name);scene+=`<g data-landmark="${kind}" transform="translate(${x} ${y})"><title>${esc(c.name)} · ${c.count} 次到访</title>${shop(kind,sign)}${rect(-76,18,152,32,paper,4)}${text(0,41,`${name} · ${c.count} 次`,19,'text-anchor="middle" font-weight="600"')}${text(-82,37,String(i+1).padStart(2,'0'),16,'text-anchor="end" font-weight="bold"')}</g>`});
    let art=`<svg xmlns="http://www.w3.org/2000/svg" width="1040" height="1110" viewBox="0 0 1040 1110" role="img" font-family="Helvetica Neue,PingFang SC,sans-serif" fill="${ink}"><title>${esc(r.year)}即刻镇旅行地图</title><desc>一个圈子一座地标，次数为年度发帖数。</desc><defs>${materials}<clipPath id="jk-town"><rect x="30" y="179" width="980" height="635" rx="6"/></clipPath></defs>${rect(0,0,1040,1110,paper)}${text(42,48,'即刻年鉴　·　地方志',21)}${text(998,48,`${r.year}年${r.source==='demo'?' · 示例':''}`,22,'text-anchor="end"')}${path('M42 65H998','none',`stroke="${ink}"`)}${text(38,148,'即刻镇旅行地图',72,`font-family="${serif}" font-weight="650"`)}${text(997,144,'TOWN   /   WALKING GUIDE',18,'text-anchor="end" letter-spacing="2"')}<g clip-path="url(#jk-town)">${scene}</g>`;
    art+=text(44,861,'小镇地标簿',30,`font-family="${serif}" font-weight="650"`)+text(996,861,`精选 ${major.length} 处　·　${visits} / ${total} 次到访`,21,'text-anchor="end"');
    major.forEach((c,i)=>{const x=44+(i%2)*490,y=906+Math.floor(i/2)*55,n=Array.from(c.name);art+=text(x,y,'0'+(i+1),19,'fill="#806549"')+text(x+40,y,n.length>12?n.slice(0,11).join('')+'…':c.name,23,'font-weight="600"')+text(x+456,y,landmark(c.name)[2],19,'text-anchor="end"')+path(`M${x} ${y+15}h456`,'none','stroke="#c6c5b4"')});
    if(!major.length)art+=text(44,934,'这一年还没有带圈子的发帖记录',26);
    return art+text(45,1080,'一条圈子动态 = 一次到访　·　店铺与道路为虚构，并非真实行程。',19)+'</svg>';
  }
  window.selectTownDistricts=select;window.renderTownMap=render;
})();

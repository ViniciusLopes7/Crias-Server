// Simulador local. Cada linha tem 75 células úteis, como Frame.Buttons da RC7.
(()=>{
'use strict';
const $=s=>document.querySelector(s),display=$('.display'),play=$('#playground'),dlg=$('dialog'),tabs=[...document.querySelectorAll('[data-view]')];
const home=['first','mods','game','terra','resources','clean','audit','monitor','net','tools'];
const areas=['monitor','m2','m3','m4','m5','m6'];
const pickers={
 menu:home,choose:[],new:['mods','terra','first'],first:['mods','terra'],terra:[null,null,null,'services'],
 net:['game',null,null,'services'],resources:['sysInfo',null,null,null,null,null,null,null,null,'clean'],
 tools:['tools0','tools1','tools2','tools3','tools4','tools5',null,'tools7','tools8','tools9'],
 tools0:['mods','game','game','game','choose',null,'play'],tools1:['services','services'],
 tools2:['backup','history','restore'],tools3:['monitor','sysInfo','audit',null,'clean','ram',null,null,'retention'],
 tools4:['modrinth',null,null,'terra'],tools5:['first'],tools7:[],tools8:[],tools9:['choose',null,'profile',null,null,null,null,'audit']
};
const gameKeys=['arrowup','arrowdown','tab','enter','c','b','e','t','l','f6','s','q','j','a','r'];
const gamePages={tab:'actions',enter:'start',b:'backup',e:'profile',l:'logs',f6:'host',s:'services',j:'play',a:'agenda',r:'restore','?':'ghelp',o:'ram',p:'retention',i:'mods',h:'history'};
const fold=s=>s.normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase();
const cycle=(n,d,len)=>(n+d+len)%len;
const safeText=s=>String(s).slice(0,70);
const processes=['  1432     1410.0 MiB   java','   829       18.3 MiB   hub','   381        9.4 MiB   systemd','   615        3.8 MiB   bash'];
let stack,state,servers,current,reserve,telemetry,parallel,profile,period,notice;
const selected=()=>servers[current],budget=()=>9967-(reserve||996);
function page(name){
 const f=name==='servers'?4:name==='system'?2:0;
 const view={name,f,query:'',fresh:true,review:false,values:name==='reserve'?[String(reserve)]:[String(selected().ram),String(selected().heap)]};
 if(name==='system')setTimeout(()=>{view.ready=true;if(state===view)render()},2000);
 return view;
}
function reset(){
 servers=['alpha','beta'].map((id,i)=>({id,ram:2048,heap:1024,running:false,backups:i?0:1,port:25565+i}));
 current=reserve=profile=period=0;parallel=telemetry=false;stack=[];state=page('servers');notice='';
}
function push(name){stack.push(state);state=page(name)}
function back(){state=stack.pop()||page('servers')}
function jump(name){
 stack=[];state=page(name==='monitor'?'system':'servers');
 if(name==='system'||name==='servers')state=page(name);
 else push(name);
}
function info(label,detail='A demonstração termina aqui. Esta operação exige o Hub instalado.'){
 push('info');state.title=label;state.detail=detail;
}
const textEntry=(q,k)=>k==='backspace'?q.slice(0,-1):k==='ctrl+u'?'':k.length===1&&q.length<40?q+k:q;
const labelAt=(r,i)=>r[i][0].slice(1).trim();
function memory(){
 const sys=state.name==='reserve',s=selected(),v=state.values,[n,h]=v.map(Number);
 const available=sys?9967-(n||996):budget(),sum=servers.reduce((a,b)=>a+b.ram,0)+(sys?0:n-s.ram);
 let error='';
 if(sys){
  if(n!==0&&(n<996||n>8943))error='Use 0 ou 996 a 8943 MiB';
  else if(servers.some(b=>b.ram>available))error='A reserva precisa deixar espaço para cada perfil.';
 }else if(n<1024||n>available)error='RAM permitida de 1024 a '+available+' MiB';
 else if(h<512||h>n-512)error='Heap de 512 a '+(n-512)+' MiB · deixe 512 MiB livres';
 const rows=frames[sys?'reserve':'ram'].slice(0,5);
 if(sys)rows[2]='│ Atual  '+(reserve||996)+' MiB  ·  Automática 996 MiB';
 else {rows[0]=' ◆ Minecraft · '+s.id;rows[2]='│ Atual  '+s.ram+' MiB de RAM  ·  '+s.heap+' MiB de heap'}
 v.forEach((val,i)=>{
  const label=(sys?'Reserva':i?'Heap Java':'RAM planejada')+'   '+val+' MiB'+(sys&&n===0?'  ·  automática':'');
  rows.push(state.review?' '+label:[(i===state.f?'›':' ')+label]);
 });
 if(!state.review)rows.push([' − 128 MiB',' + 128 MiB']);
 if(error)rows.push('╭ Revise o valor ','│ '+error,'╰');
 else rows.push('╭ Se todos os perfis rodarem juntos ','│ RAM '+sum+' / '+available+' MiB    CPU 300 / 900%','│ '+(sum>available?'Todos juntos excedem o orçamento · use menos instâncias':'RAM e CPU dentro do orçamento'),'╰');
 rows.push(...(state.review?frames.review.slice(-4):frames.ram.slice(-2)));
 return {rows,error};
}
function edit(k,i){
 const v=state.values,n=v.length,sys=state.name==='reserve';
 if(state.review){
  if(k==='escape'||i===0)state.review=false;
  else if(k==='enter'){
   if(sys)reserve=Number(v[0]);else [selected().ram,selected().heap]=v.map(Number);
   back();notice='Alteração simulada. Os valores só valem nesta página.';
  }
  return;
 }
 if(i>=0&&i<n){state.f=i;state.fresh=true;return}
 if(i>=n)k=['arrowdown','arrowup','enter','escape'][i-n];
 const j=state.f;
 if(k==='escape')back();
 else if(k==='enter'){const {error}=memory();if(error)notice=error;else state.review=true}
 else if(['tab','arrowleft','arrowright'].includes(k)){state.f=(j+1)%n;state.fresh=true}
 else if(k==='arrowup'||k==='arrowdown'){
  let next=(Number(v[j])||(sys?996:0))+(k==='arrowup'?128:-128);
  v[j]=String(sys&&next<996?0:Math.max(0,Math.min(999999999,next)));state.fresh=true;
 }else if(/^\d$/.test(k)||k==='backspace'||k==='ctrl+u'){
  v[j]=textEntry(state.fresh&&k.length===1?'':v[j],k).slice(0,9);state.fresh=false;
 }
}
function game(k){
 const s=selected();
 if(k==='q'||k==='escape')return back();
 if(k==='arrowup'||k==='arrowdown'){current=1-current;return}
 if(k==='t'){telemetry=!telemetry;return}
 if(k==='m'){parallel=!parallel;return}
 if(k==='c'||k==='l'){
  if(!s.running&&k==='c'){notice='Inicie a instância antes de abrir o console.';return}
  return push(k==='c'?'console':'logs');
 }
 if(k==='d'){notice='MiB atual 0 | antigas 0 | backups 0';return}
 if(k==='g'){notice=telemetry?'A demonstração não coleta métricas reais.':'Ative a coleta com T.';return}
 if(k==='r'&&!s.backups){notice='Nenhum backup nesta instância.';return}
 if(gamePages[k])push(gamePages[k]);
 else if(k.length===1)info('Ação do Minecraft');
}
function homeRows(name){
 const s=selected(),r=structuredClone(frames[name]);
 if(name==='servers'){
  r[3][0]=' S '+s.id+' ▾';r[6]='│ Mundo   world   ·   Porta '+s.port;
  r[7]='│ RAM planejada  '+s.ram+' MiB   ·   Heap  '+s.heap+' MiB';
  r[8]='│ CPU  150%   ·   Java padrão   ·   Backups '+s.backups;
 }else{
  if(!state.ready)r[7]=r[7].replace('0.4%','…');
  r[5]=r[5].replace(' 996',String(reserve||996).padStart(4));
  r[6]=r[6].replace('8971',String(budget()).padStart(4)).replace('7608',String(Math.min(7608,budget())).padStart(4));
 }
 let i=0;
 for(const row of r)if(Array.isArray(row))row.forEach((v,j)=>{row[j]=(!state.search&&i===state.f?'›':v[0]==='›'?' ':v[0])+v.slice(1);i++});
 if(state.search){
  r.pop();r.push(' Busca • '+state.query);
  const hit=state.query?frames.menu.slice(2,12).findIndex(a=>fold(a[0]).includes(fold(state.query))):-1;
  state.hit=hit;r.push(hit>=0?['◆Enter abrir · '+labelAt(frames.menu,hit+2)]:state.query?' → Sem resultado':' → Digite para buscar · Esc cancela');
 }
 return r;
}
function listData(n){
 if(n==='actions')return frames.actions.slice(3,-2).map(x=>x[0].slice(1));
 if(n==='msearch')return areas.map(a=>frames[a][0].split(' · ').pop().trim());
 if(n==='proc')return processes;
 return frames[n].slice(2,-3).map(x=>x[0].slice(1));
}
function filtered(n){
 const items=listData(n).map((label,index)=>({label,index}));
 if(!state.query)return items;
 const q=fold(state.query);
 return items.filter(({label})=>/^\d+$/.test(q)&&n!=='proc'?label.trim().split(' ')[0]===q:fold(label).includes(q));
}
function listRows(n){
 const rows=filtered(n),j=state.f,q=state.query;
 const list=rows.map(({label},i)=>[(j===i?'›':' ')+label]);
 if(n==='actions'){
  const first=Math.max(0,Math.min(j-7,rows.length-14));state.offset=first;
  return [' ◆ Ações  /  Minecraft  /  '+selected().id,' Buscar • '+q,'',...list.slice(first,first+14),' '+(rows.length?j+1:0)+'/'+rows.length+'   ↑↓ escolher · Enter abrir · digite para filtrar',frames.actions.at(-1)];
 }
 if(n==='proc')return [' ◆ Sistema  /  Processos  ·  somente leitura',' '+list.length+' de 4 visíveis • PID / RSS / nome',' Filtrar por PID ou nome  › '+q,...list,...Array(14-list.length).fill(''),rows.length?' '+(j+1)+'/'+rows.length+'  ·  PID '+rows[j].label.trim().split(' ')[0]+'  ·  UID 1000  ·  estado S':' Nenhum processo', [' F5 Atualizar',' Ctrl+U Limpar',' Esc Voltar'],' ↑↓ ou roda seleciona · PgUp/PgDown muda a página'];
 if(n==='msearch')return [frames[stack.at(-1).name][0],' Buscar · '+q,...list,[' Esc Voltar']];
 const r=frames[n],hint=!q&&j===0?r.at(-3):' '+(rows.length?j+1:0)+'/'+rows.length+'  '+(q?'Busca • '+q:rows[j]?.label.trim());
 return [...r.slice(0,2),...list,rows.length?hint:' Sem resultado • '+q,...r.slice(-2)];
}
function listKey(n,k,i,delta){
 const data=filtered(n),size=Math.min(data.length,n==='actions'?14:99);
 if(i>=size)k=({actions:['ctrl+u','escape'],proc:['f5','ctrl+u','escape'],msearch:['escape']}[n]||['?','escape'])[i-size];
 if(k==='escape'){if(state.query){state.query='';state.f=0}else back();return}
 if(delta){if(data.length)state.f=cycle(state.f,delta,data.length);return}
 if(k==='f5'){notice='Amostra de demonstração atualizada.';return}
 if(i>=0&&i<size){state.f=i+(state.offset||0);k='enter'}
 const item=data[state.f];
 if(k==='?'&&item)return info(item.label.trim(),'Use Enter para selecionar a opção. Esc retorna à lista.');
 if(k!=='enter'){state.query=textEntry(state.query,k);state.f=0;return}
 if(!item)return;
 const id=item.index;
 if(n==='choose'){current=id;back();return}
 if(n==='actions'){back();game(item.label.trim().split(' ')[0]);return}
 if(n==='msearch'){back();if(['mh','md'].includes(state.name))back();state=page(areas[id]);return}
 if(n==='proc')return info('Processo de exemplo',item.label.trim());
 const target=pickers[n][id];
 if(target)push(target);else info(item.label.trim());
}
const isList=n=>Object.hasOwn(pickers,n)||['actions','proc','msearch'].includes(n);
const isMonitor=n=>areas.includes(n)||n==='mh'||n==='md';
const dash={servers:['servers','system','choose','new','game','ram','net','menu','tools','refresh'],system:['servers','system','monitor','proc','resources','reserve','net','audit','clean','menu','tools','refresh']};
const fieldCounts={profile:5,play:4,agenda:1,retention:2};
function data(){
 const n=state.name,s=selected();
 if(n==='info')return [' ◆ Demonstração  /  RC7','','╭ '+safeText(state.title)+' ','│ '+state.detail,'╰','',[' Esc Voltar']];
 if(n==='console')return [' ◆ Console · '+s.id,' [Server thread/INFO] Done!',' [Server thread/INFO] There are 0 of a max of 16 players online.','',' Console simulado · somente leitura',[' Esc Voltar']];
 if(n==='ram'||n==='reserve')return memory().rows;
 if(dash[n])return homeRows(n);
 if(isList(n))return listRows(n);
 const source=n==='game'&&telemetry?'telemetry':n==='m6'?['m6','mp','mp2'][profile]:n;
 const replace=x=>x.replaceAll('alpha',s.id).replace('25565',s.port).replace('2048',s.ram).replace('1024',s.heap);
 const r=frames[source].map(x=>Array.isArray(x)?x.map(replace):replace(x));
 if(n==='game'){
  r[0]=r[0].replace('Exclusivo',parallel?'Simultâneo':'Exclusivo').replace('Ativos 0','Ativos '+servers.filter(a=>a.running).length);
  r[3]=r[3].replace('1/2',(current+1)+'/2');
  if(s.running){
   r[3]=r[3].replace('parado','ativo');r[telemetry?10:9][0]='◆Enter Parar';
   if(telemetry)r[7]='│ CPU %   8.3     RSS MiB   '+Math.floor(s.heap*.72);
  }
 }else if(n==='start'&&s.running)r[4]=r[4].replace('Iniciar','Parar');
 else if(n==='logs'&&s.running)r[1]='[Server thread/INFO] Done!  ·  Simulação';
 else if(n==='history')r[5]='│ 0 anteriores | '+s.backups+' backups';
 else if(n==='restore')r[1]='╭ Backup '+(state.f+1)+'/'+s.backups+' ';
 else if(n==='host'||n==='sysInfo')return r.map(x=>typeof x==='string'?x.replace('996 MiB |',(reserve||996)+' MiB |').replace('8971',budget()):x);
 else if(n==='monitor')r[9]=' Histórico '+[1,5,15,60][period]+' min | H: janela';
 else if(n==='m2'&&servers.some(a=>a.running))r[4]=' minecraft.service: indisponível · sessão local ativa';
 else if(n==='mods'||n==='minecraft'||n==='modrinth'){
  r[n==='modrinth'?3:4]='│ > '+state.query+'▏';
  if(n==='minecraft'){
   r[0]=' ◆ Nova instância   /   '+stack.at(-1).query;
   for(let j=0;j<6;j++){const row=r[1+Math.floor(j/3)];row[j%3]=(j===state.f?'◆':' ')+row[j%3].slice(1)}
   if(state.f)r[3]='╭ Versão do Minecraft ';
   if(state.optional)r[7][1]=' F4 Opcionais · sim';
  }
 }else if(fieldCounts[n]){
  for(let i=0;i<fieldCounts[n];i++){
   const line=r[i+2][0].slice(1);
   r[i+2][0]=(i===state.f?'›':' ')+(state.draft?.[i]===undefined?line:line.split('   ')[0]+'   '+state.draft[i]);
  }
  if(n==='play'&&state.draft?.[3])r[6]=r[6].map((x,i)=>(state.diff===i?'◆':' ')+x.slice(1));
  if(n==='agenda'&&state.draft?.[0])r[3]=r[3].map((x,i)=>(state.diff===i?'◆':' ')+x.slice(1));
 }
 return r;
}
function update(k,i=-1){
 const n=state.name,s=selected(),delta=['arrowdown','arrowright','tab'].includes(k)?1:['arrowup','arrowleft'].includes(k)?-1:0;
 notice='';
 if(dash[n]){
  let dest=dash[n][i];
  if(state.search&&(i<0||i===dash[n].length)){
   if(k==='enter'||i>=0){if(state.hit>=0){const target=home[state.hit];state.query='';state.search=false;push(target)}}
   else if(k==='escape'){state.query='';state.search=false}
   else state.query=textEntry(state.query,k);
   return;
  }
  state.search=false;state.query='';
  if(delta){state.f=cycle(state.f,delta,dash[n].length);return}
  if(k==='escape'||k==='q'){if(stack.length)back();else {display.blur();notice='Teclado liberado. Clique no painel para continuar.'}return}
  if(k==='enter')dest=dash[n][state.f];
  if(!dest)dest=({s:n==='servers'?'choose':null,p:n==='system'?'proc':null,r:n==='servers'?'ram':'reserve',f2:'menu','?':'menu','/':'menu',f6:n==='servers'?'system':'servers',f5:'refresh'})[k];
  if(dest==='refresh')notice='Dados de exemplo atualizados.';
  else if(dash[dest])state=page(dest);
  else if(dest)push(dest);
  else if(k==='ctrl+f'||k.length===1){state.search=true;state.query=k.length===1?k:''}
  return;
 }
 if(n==='ram'||n==='reserve')return edit(k,i);
 if(n==='game')return game(i>=0?gameKeys[i]:k);
 if(isList(n))return listKey(n,k,i,delta);
 if(k==='escape')return back();
 if(isMonitor(n)){
  if(i>=0)k=display.querySelectorAll('button')[i].dataset.key;
  if(k==='q'){if(n==='mh'||n==='md')back();back();return}
  if(k==='?')return push('mhelp');
  if(k==='/')return push('msearch');
  if(k==='p'&&n==='m6'){profile=(profile+1)%3;return}
  if(k==='h'&&n==='monitor'){period=(period+1)%4;return}
  if(k==='enter'&&n==='m3')return push('mh');
  if(k==='escape')return back();
  if((n==='mh'||n==='md')&&['arrowup','arrowdown'].includes(k)){state=page(n==='mh'?'md':'mh');return}
  if(delta||/^[1-6]$/.test(k)){
   if(n==='mh'||n==='md')back();
   state=page(areas[delta?cycle(areas.indexOf(state.name),delta,6):Number(k)-1]);
  }
  return;
 }
 if(n==='start'||n==='backup'){
  if(i===0)return back();
  if(k==='enter'){
   if(n==='backup'){s.backups++;notice='Backup simulado. Nenhum arquivo foi criado.'}
   else{
    if(!s.running&&!parallel)servers.forEach(a=>a.running=false);
    s.running=!s.running;notice=s.running?'Partida simulada. Experimente T para ver a telemetria.':'Parada simulada.';
   }
   back();
  }
  return;
 }
 const btn=i>=0?display.querySelectorAll('button')[i]:null;
 if(btn?.dataset.key==='escape')return back();
 if(n==='mods'||n==='modrinth'||n==='minecraft'){
  if(n==='minecraft'&&i>=0&&i<6){state.f=i;return}
  if(n==='minecraft'&&['arrowright','arrowleft'].includes(k)){state.f=cycle(state.f,delta,6);return}
  if(btn)k=btn.dataset.key;
  if(k==='f4'){state.optional=!state.optional;return}
  if(k==='f3')return info('Configuração avançada');
  if(k==='enter'){
   if(n==='mods'){
    if(!/^[a-z][a-z0-9-]{0,23}$/.test(state.query)||servers.some(a=>a.id===state.query)){notice='Digite um ID novo, como aventura.';return}
    push('minecraft');
   }else info(n==='modrinth'?'Busca no Modrinth':'Instalação','A demo não acessa a internet nem baixa jogos.');
  }else state.query=textEntry(state.query,k);
  return;
 }
 if(fieldCounts[n]){
  const count=fieldCounts[n];state.draft??={};
  if(i>=0&&i<count){state.f=i;state.fresh=true;return}
  if(delta){state.f=cycle(state.f,delta,count);state.fresh=true;return}
  if(n==='agenda'&&i>=1&&i<=3){state.diff=i-1;state.draft[0]=['30m','2h','off'][i-1];return}
  if(n==='play'&&i>=4&&i<=7){state.diff=i-4;state.draft[3]=['peaceful','easy','normal','hard'][i-4];return}
  if(btn)k=btn.dataset.key;
  if(k==='enter'||k==='f4')return info('Revisão de exemplo','Este formulário é ilustrativo. Os dados não serão gravados.');
  const j=state.f;
  state.draft[j]=textEntry(state.fresh?'':state.draft[j]||'',k);state.fresh=false;return;
 }
 if(n==='restore'&&(delta||i===0||i===1)){state.f=cycle(state.f,delta||(i===0?-1:1),s.backups);return}
 if(n==='services'){
  if(i===0||i===1||delta){current=1-current;return}
  const key=btn?.dataset.key||k;
  if(key==='v')return push('agenda');
  if(key==='l')return push('logs');
  if(key==='c')return push('profile');
  if(key==='s'){notice='Consulta simulada.';return}
 }
 if(k==='q'||n==='info'&&k==='enter')return back();
 if(btn||k==='enter')info(btn?.getAttribute('aria-label')||'Operação local');
}
const colors={
 title:['#ffd7ff','#262626'],body:['#d7d7ff','#1c1c1c'],top:['#d7afff','#262626'],box:['#eee','#262626'],end:['#8787af','#262626'],
 ' ':['#dadada','#3a3a3a'],'◆':['#ffd7ff','#5f5f87'],'›':['#1c1c1c','#d7afff']
};
const svg=(tag,props)=>{
 const node=document.createElementNS('http://www.w3.org/2000/svg',tag);
 for(const [k,v] of Object.entries(props))node.setAttribute(k,v);
 return node;
};
const keyOf=label=>{
 const key=label.trim().split(' ')[0].toLowerCase();
 return ({'↑':'arrowup','↓':'arrowdown',esc:'escape',continuar:'enter',limpar:'ctrl+u'})[key]||key;
};
function render(){
 const rows=data(),height=Math.max(16,rows.length)*20+20;
 const pic=svg('svg',{viewBox:'0 0 780 '+height,fill:'#101012'});
 const out=document.createDocumentFragment();out.append(pic);
 function cell(x,y,w,label,role){
  const [color,bg]=colors[role],width=w*10;
  pic.append(svg('rect',{x,y,width,height:20,fill:bg}));
  if(!label.trim())return;
  const text=svg('text',{x,y:y+15,fill:color,textLength:width,lengthAdjust:'spacingAndGlyphs','font-weight':['title','›'].includes(role)?700:400});
  text.textContent=(label.length>w?label.slice(0,w-1)+'…':label.padEnd(w)).replaceAll(' ','\u00a0');
  pic.append(text);
 }
 let id=0;
 rows.forEach((row,j)=>{
  const y=10+j*20;
  if(!Array.isArray(row)){
   const role=j===0?'title':({'╭':'top','│':'box','╰':'end'})[row[0]]||'body';
   if(role==='top'||role==='end')row=row.slice(0,74).padEnd(74,'─')+(role==='top'?'╮':'╯');
   if(role==='box')row=row.slice(0,73).padEnd(74)+'│';
   cell(10,y,75,row,role);return;
  }
  let col=0;
  row.forEach((value,index)=>{
   const left=row.length-index,w=Math.floor((75-col-left+1)/left),x=10+10*col;
   const label=value.slice(1),mark=value[0];
   cell(x,y,w,mark+'['+(label.length>w-3?label.slice(0,w-4)+'…':label.padEnd(w-3))+']',mark);
   const hit=document.createElement('button');
   hit.tabIndex=-1;hit.dataset.key=keyOf(label);hit.dataset.index=id++;
   hit.setAttribute('aria-label',label.trim());hit.title=label.trim();
   if(mark==='›')hit.dataset.focus='true';
   Object.assign(hit.style,{left:x/7.8+'%',top:y*100/height+'%',width:w*10/7.8+'%',height:2000/height+'%'});
   out.append(hit);col+=w+1;
  });
 });
 display.replaceChildren(out);display.dataset.screen=state.name;
 const path=[state,...stack.slice().reverse()].map(x=>x.name);
 const tab=path.map(name=>tabs.find(b=>b.dataset.view===name||b.dataset.view==='monitor'&&isMonitor(name))).find(Boolean);
 tabs.forEach(b=>b.setAttribute('aria-pressed',String(b===tab)));
 const input=$('#typing');
 const numeric=['ram','reserve'].includes(state.name);
 input.hidden=state.review||!(numeric||state.search||['proc','actions','mods','minecraft','modrinth','msearch'].includes(state.name));
 input.inputMode=numeric?'numeric':'text';
 const val=numeric?state.values[state.f]:state.query;
 if(input.value!==val)input.value=val;
 input.placeholder=numeric?'Valor em MiB':'Digite aqui';
 input.setAttribute('aria-label',numeric?'Valor em MiB':'Entrada da demonstração');
 const tip=state.review||['start','backup'].includes(state.name)?'Enter confirma a simulação. Esc cancela.':
 ['ram','reserve'].includes(state.name)?'Digite o valor em MiB ou use ↑ ↓. Tab muda de campo.':
 state.search?'Digite para buscar. Enter abre o resultado.':
 state.name==='game'?'Experimente ↑ ↓ para trocar de instância ou Tab para ver as ações.':
 isMonitor(state.name)?'Use 1 a 6 para mudar de aba ou Q para sair do monitor.':
 state.name==='servers'?'Experimente R para editar a RAM, F6 para ver o sistema ou Enter para abrir o Minecraft.':
 'Esc volta à tela anterior. Alterações são simuladas.';
 $('.note').textContent=notice||tip;
}
function dispatch(k,i=-1){
 const prior=state,viewport=display.parentElement;
 update(k,i);render();
 if(!dlg.open&&prior===state&&k==='escape'&&!stack.length&&dash[state.name])return;
 if(display!==document.activeElement&&!(prior===state&&k==='escape'&&!state.search))display.focus({preventScroll:true});
 if(prior!==state){viewport.scrollLeft=0;viewport.scrollTop=0}
 const focus=display.querySelector('[data-focus]');
 if(focus&&i<0){
  const b=focus.getBoundingClientRect(),v=viewport.getBoundingClientRect();
  if(b.left<v.left||b.right>v.right)viewport.scrollLeft+=b.left-v.left-12;
  if(b.top<v.top||b.bottom>v.bottom)viewport.scrollTop+=b.top-v.top-12;
 }
}
const input=$('#typing');
input.onfocus=()=>input.select();
input.oninput=()=>{
 if(['ram','reserve'].includes(state.name)){
  state.values[state.f]=input.value.replace(/[^0-9]/g,'').slice(0,9);
  state.fresh=false;
 }else{
  state.query=input.value.slice(0,40);
  if(isList(state.name))state.f=0;
 }
 render();
};
input.onkeydown=e=>{
 if(['Enter','Escape'].includes(e.key)){e.preventDefault();dispatch(e.key.toLowerCase())}
};
display.onclick=e=>{
 const b=e.target.closest('button');
 display.focus({preventScroll:true});
 if(b)dispatch('',Number(b.dataset.index));
};
display.oncontextmenu=e=>{if(e.pointerType==='touch')return;e.preventDefault();dispatch('escape')};
display.onkeydown=e=>{
 if(e.metaKey||e.altKey||e.shiftKey&&e.key==='Tab'||e.ctrlKey&&!['f','u'].includes(e.key))return;
 const k=(e.ctrlKey?'ctrl+':'')+e.key.toLowerCase();
 if(k.length>1&&!/^(arrow(up|down|left|right)|enter|tab|backspace|escape|f[2-6]|ctrl\+[fu])$/.test(k))return;
 e.preventDefault();
 if(!e.repeat||k.startsWith('arrow')||k==='backspace')dispatch(k);
};
let lastWheel=0;
display.addEventListener('wheel',e=>{
 if(document.activeElement!==display||e.ctrlKey||Math.abs(e.deltaY)<=Math.abs(e.deltaX))return;
 if(!dash[state.name]&&!isList(state.name)&&!isMonitor(state.name)&&!['game','ram','reserve'].includes(state.name))return;
 e.preventDefault();if(Date.now()-lastWheel<100)return;
 lastWheel=Date.now();dispatch(e.deltaY>0?'arrowdown':'arrowup');
},{passive:false});
tabs.forEach(tab=>tab.onclick=()=>{notice='';jump(tab.dataset.view);render();display.focus({preventScroll:true});display.parentElement.scrollLeft=0;display.parentElement.scrollTop=0});
document.querySelectorAll('.controls [data-key]').forEach(b=>b.onclick=()=>dispatch(b.dataset.key));
$('#restart').onclick=()=>{reset();render();display.parentElement.scrollLeft=0;display.focus({preventScroll:true})};
$('#zoom').onclick=()=>{dlg.append(play);dlg.showModal();display.focus({preventScroll:true})};
$('#close').onclick=()=>dlg.close();
dlg.onclose=()=>{$('.terminal').append(play);$('#zoom').focus({preventScroll:true})};
dlg.onclick=e=>{if(e.target===dlg)dlg.close()};
reset();render();
})();

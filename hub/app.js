const tabs=document.querySelectorAll('[data-view]');
for(const tab of tabs) tab.onclick=()=>{
 for(const other of tabs){
  const active=other===tab;
  other.setAttribute('aria-pressed',active);
  document.getElementById(other.dataset.view).hidden=!active;
 }
 document.querySelector('figcaption').textContent=tab.querySelector('span').firstChild.nodeValue+' · Prévia da RC7 com dados de exemplo';
};
const copy=document.querySelector('#copy'),cmd=document.querySelector('#cmd'),result=copy.querySelector('span');
let reset;
copy.onclick=async()=>{
 clearTimeout(reset);
 try{await navigator.clipboard.writeText(cmd.textContent);result.textContent='Copiado!'}
 catch{
  const range=document.createRange();range.selectNodeContents(cmd);
  const selection=window.getSelection();selection.removeAllRanges();selection.addRange(range);
  result.textContent=document.execCommand('copy')?'Copiado!':'Copie a seleção';
 }
 reset=setTimeout(()=>result.textContent='Copiar',2600);
};

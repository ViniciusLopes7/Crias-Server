const tabs=document.querySelectorAll('[data-view]');
for(const tab of tabs) tab.onclick=()=>{
 for(const other of tabs){
  const active=other===tab;
  other.setAttribute('aria-pressed',active);
  const frame=document.getElementById(other.dataset.view);
  frame.toggleAttribute('hidden',!active);
  if(active) frame.parentElement.scrollLeft=0;
 }
 document.querySelector('figcaption').textContent=tab.dataset.desc;
};
const dialog=document.querySelector('dialog');
document.querySelector('#zoom').onclick=()=>{
 const frame=document.querySelector('.screen:not([hidden])').cloneNode(true);
 frame.removeAttribute('id');
 dialog.querySelector('strong').textContent=frame.getAttribute('aria-label');
 const viewport=dialog.querySelector('.viewport');
 viewport.replaceChildren(frame);
 dialog.showModal();
 viewport.scrollLeft=0;
};
document.querySelector('#close').onclick=()=>dialog.close();
dialog.onclick=e=>{if(e.target===dialog)dialog.close()};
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
document.querySelector('figure .viewport').onclick=()=>document.querySelector('#zoom').click();

const automation=document.getElementById('automacao');
function revealAutomation(){
 if(location.hash==='#automacao') automation.open=true;
}
revealAutomation();
window.addEventListener('hashchange',revealAutomation);
document.querySelector('a[href="#automacao"]').addEventListener('click',()=>{automation.open=true});
for(const copy of document.querySelectorAll('.copy')){
 const cmd=copy.closest('.command').querySelector('code'),result=copy.querySelector('span');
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
}

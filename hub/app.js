const ssh=document.querySelector('#ssh');
function showSSH(){
 if(location.hash==='#ssh') ssh.open=true;
}
showSSH();
window.addEventListener('hashchange',showSSH);
document.querySelector('a[href="#ssh"]').onclick=()=>{ssh.open=true};
for(const copy of document.querySelectorAll('.copy')){
 const cmd=copy.parentElement.querySelector('code'),result=copy.querySelector('span');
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

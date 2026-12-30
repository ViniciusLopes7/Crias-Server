// Paisagem em pixels do Crias Hub. A semente fixa mantém as estrelas no mesmo lugar.
(()=>{
const c=document.querySelector('canvas'),g=c.getContext('2d'),W=c.width,H=c.height
let seed=599
const rnd=()=>((seed=seed*16807%2147483647)/2147483647), r=n=>Math.floor(n*rnd())
function box(x,y,w,h,col){g.fillStyle=col;g.fillRect(Math.floor(x),Math.floor(y),w,h)}
function glow(x,y,d,col){const a=g.createRadialGradient(x,y,0,x,y,d);a.addColorStop(0,col);a.addColorStop(1,col.slice(0,7)+'00');box(x-d,y-d,2*d,2*d,a)}
const sky=g.createLinearGradient(0,0,0,200)
;['#100f28','#29205a','#60439e','#b572be','#fa9eae','#ffbf9c'].forEach((v,i)=>sky.addColorStop(i/5,v))
box(0,0,W,H,sky)
for(let i=0;i<300;i++){
 let x=r(W),y=r(139)
 box(x,y,1,1,'#ebdafa'+(30+r(65)))
 if(i%24===0){box(x-1,y,3,1,'#eed6ff');box(x,y-1,1,3,'#fff4eb');glow(x,y,8,'#d7c5ff77')}
}
let mx=220,my=76
glow(mx,my,94,'#eaaeff88');glow(mx,my,48,'#ffbfea99')
for(let y=-24;y<=24;y++){let a=Math.round(Math.sqrt(594-y*y));box(mx-a,my+y,2*a,1,y<3?'#fff3de':y<16?'#ffe4d5':'#ffd6dd')}
for(let i=0;i<18;i++){
 let x=r(390),y=81+r(62)
 for(let j=0;j<10;j++){
 let xx=x+r(44),yy=y-r(6),w=10+r(41)
 box(xx,yy,w,1+r(3),'#8e59b0aa');box(xx,yy+3,w-5,1,'#ffc4d855')
 }
}
function ridge(points,shade,lit,offset){
 let heights=[]
 for(let i=1;i<points.length;i++){
 let [a,b]=points[i-1],[d,e]=points[i],noise=0
 for(let x=a;x<d;x++){
 if(x%2===0)noise=(noise+r(5)-2)*.84
 let y=Math.floor(b+(e-b)*(x-a)/(d-a)+noise)
 heights[x]=y
 box(x,y,1,200-y,shade)
 if(e<b&&lit){let n=Math.floor((Math.sin(x/3)+1)*4+offset+r(6));box(x,y,1,n,lit);if(r(4)==0)box(x,y+n+2,1,3,lit)}
 }
 }
 return heights
}
ridge([[0,142],[66,99],[155,155],[180,126],[199,145],[221,133],[247,151],[288,108],[309,127],[344,81],[396,134],[420,106]],'#7753a1','#b77cc0',4)
ridge([[0,136],[74,122],[108,148],[138,130],[161,150],[190,166],[209,148],[227,165],[256,143],[267,147],[291,124],[350,150],[409,121],[420,120]],'#503982','#9363ab',2)
function pine(x,y,h,dark,light){
 box(x-1,y-h,2,h,dark)
 for(let j=2;j<h*.87;j+=Math.max(2,Math.floor(h/11))){
 let width=Math.floor(j*.215)+1
 for(let i=-width;i<=width;i++){
 let yy=y-h+j+Math.floor(Math.abs(i)*.78)-r(2)
 box(x+i,yy,1,Math.ceil(h/9)+r(2),dark)
 if(light&&i<0&&r(4)!==1)box(x+i,yy,1,1+r(2),light)
 }
 }
}
let heights=ridge([[0,149],[98,146],[140,154],[202,185],[230,176],[255,168],[347,152],[420,139]],'#352967',null)
for(let x=0;x<W;x+=2+r(3))pine(x,heights[x]+5,7+r(13),'#352967')
for(let y=189;y<H;y++){
 box(0,y,W,1,y<198?'#9d69b2':y<218?'#654996':'#44367b')
 for(let i=0;i<60;i++)box(r(W),y,1+r(14),1,r(2)?'#2f235a55':'#da99eb33')
 for(let i=0;i<4;i++)box(mx+r(y-170)-(y-170)/2,y,1+r(11),1,r(2)?'#ffd6cd99':'#ff9dca66')
}
function shore(begin,end,y,col){
 for(let x=begin;x<end;x+=3){let h=y+Math.floor(Math.sin(x/15)*2)
 box(x,h,3,5,col);if(r(2))pine(x,h+2,8+r(20),col)}
}
shore(0,173,188,'#241e4d');shore(237,420,187,'#261e51')
for(let i=0;i<33;i++)pine(307+r(130),186,44+r(91),'#211938','#463275')
for(let i=0;i<9;i++)pine(118+r(27),208,45+r(63),'#181735','#312456')
function land(start,base,end,dir){
 for(let i=0;i<end;i+=6){
 let x=start+i*dir,y=base-Math.min(24,Math.floor(i/12)*6)+r(2)
 box(x,y,6,H-y,'#12122a')
 for(let j=y;j<H;j+=6){
 box(x,j,6,6,['#211b39','#16162e','#292043','#1c1936'][r(4)])
 box(x+r(3),j+r(4),2,2,'#34234b')
 }
 box(x,y,6,3,'#7553a5');box(x,y+2,6,r(4)+1,'#49335f');box(x,y,6,1,'#b17ac0')
 for(let j=0;j<4;j++)box(x+r(6),y-r(4),1,4,'#7652a0')
 }
}
land(240,199,190,1);land(162,226,172,-1)
for(let x of [245,249,253]){box(x,198,4,80,x===249?'#8e80de':'#645cc3'); for(let i=0;i<10;i++)box(x+r(4),198+r(52),1,4+r(6),'#a69eff')}
box(245,196,12,2,'#d1b0ff')
pine(285,173,75,'#151630','#3d3263')
pine(366,181,125,'#121329','#392961')
pine(387,181,95,'#100f24','#282042')
// Chalé, vigas e janelas
box(300,141,50,34,'#482743')
for(let y=142;y<175;y+=4){box(300,y,50,2,'#63334a');box(301,y,23,1,'#a15057')}
box(335,108,7,23,'#392040');box(334,106,9,3,'#582c47')
for(let i=0;i<10;i++)box(336+Math.sin(i*.7)*4,101-i*4,5+r(4),5,'#e2b7ec50')
for(let i=0;i<=14;i++){
 box(312-i*1.5,114+i*2,23+i*3+7,3,'#201837')
 box(312-i*1.5,114+i*2,23+i*3+7,1,'#583366')
 box(312-i*1.5,114+i*2,i*3+2,3,'#793b50')
 box(309-i*1.5,114+i*2,4,3,'#ea825f')
 box(313+i*1.5,114+i*2,4,3,'#2b1736')
}
for(let x of [300,324,348])box(x,144,3,31,'#271631')
function windowAt(x,y,w,h){
 glow(x+w/2,y,19,'#ff743688');box(x-1,y-1,w+2,h+2,'#301631');box(x,y,w,h,'#ffac48');box(x,y+1,w,h-3,'#ffe58b')
 box(x+Math.floor(w/2),y,1,h,'#903c28');box(x,y+Math.floor(h/2),w,1,'#903c28')
}
windowAt(310,130,7,8);windowAt(305,151,6,9);windowAt(332,149,11,10)
box(314,151,8,23,'#351c31');box(316,153,4,10,'#ffa544')
for(let x=266;x<=356;x+=9){box(x,166,2,10,'#271332');box(x,167,9,2,'#7d414a')}
for(let x of [267,294,357]){
 box(x,158,2,10,'#3a2130');glow(x,157,14,'#ff7d2ddd');box(x-1,155,4,5,'#ff933d');box(x,155,2,4,'#fff3aa')
}
for(let i=0;i<45;i++){let x=245+r(142),y=126+r(74);box(x,y,1,1,'#ffc68f');glow(x,y,4,'#ff905a55')}
pine(410,217,167,'#0c0c1a','#19172e');pine(117,245,162,'#101020','#272044')
})()

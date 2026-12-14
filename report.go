package main

const page = `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>AgentReplay</title>
<style>body{background:#12151d;color:#ebedf4;font:16px system-ui;margin:4vw}header{position:sticky;top:0;background:#12151d;padding:14px 0;z-index:1}main{display:flex;gap:24px}section{flex:1;min-width:0}article{padding:16px 22px;border-left:3px solid #8c94fd;background:#202532;margin:12px 0}small{color:#aebbd2}b{color:#98f6cb}pre{white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.55}button,input{accent-color:#98f6cb;font:inherit;padding:8px;max-width:90%}h1{letter-spacing:-1px}.error{border-color:salmon}.tool{border-color:orange}article{overflow-wrap:anywhere}@media(max-width:650px){main{display:block}}</style>
<header><h1>AgentReplay</h1><button id="play">Replay</button> <input id="seek" aria-label="Event" type=range min=1><output id="pos"></output> <input type=search id="filter" placeholder="Filter events"></header>
<main>{{range $i,$r:=.}}<section><h2>Run {{$i}} · {{len .Rows}} events</h2><small>{{.Duplicates}} repeated calls · {{.Tokens}} reported tokens · USD {{printf "%.4f" .Cost}} reported · {{.Skipped}} skipped</small>
{{range .Rows}}<article class="{{.Type}}"><small>{{.Timestamp}}</small><p><b>{{.Type}}</b> {{.Tool}} {{.Path}}</p><pre>{{.Text}}</pre></article>{{end}}</section>{{end}}</main>
<script>
const groups=Array.from(document.querySelectorAll('section'),s=>Array.from(s.querySelectorAll('article')));
const slider=document.querySelector('#seek'),query=document.querySelector('#filter'),btn=document.querySelector('#play');
slider.max=Math.max(...groups.map(g=>g.length));slider.value=slider.max;
function draw(){document.querySelector('#pos').textContent=slider.value+' / '+slider.max;for(const g of groups)g.forEach((el,i)=>el.hidden=i>=Number(slider.value)||!el.textContent.toLowerCase().includes(query.value.toLowerCase()))}
slider.oninput=query.oninput=draw;draw();let timer;
function stop(){clearInterval(timer);timer=null;btn.textContent='Replay'}
btn.onclick=()=>{if(timer)return stop();if(slider.value===slider.max)slider.value=1;draw();btn.textContent='Pause';timer=setInterval(()=>{slider.stepUp();draw();if(slider.value===slider.max)stop()},650)}
</script>`

package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1820 — Hostel and Guesthouse Planner</title>
<style>
:root{--accent:#fb923c;--accent2:#facc15;--bg:#0a0f14;--card:rgba(255,255,255,.07);--line:rgba(255,255,255,.16);--text:#f2f7f5;--muted:#a9bcb6}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 12% -8%,color-mix(in srgb,var(--accent) 32%,transparent),transparent),radial-gradient(800px 480px at 95% 0%,color-mix(in srgb,var(--accent2) 26%,transparent),transparent),var(--bg);color:var(--text);min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;flex-wrap:wrap;gap:12px;align-items:center;background:var(--card);border:1px solid var(--line);border-radius:999px;padding:10px 20px;backdrop-filter:blur(10px)}
.brand b{font-size:20px}.brand span{color:var(--muted)}
.langs{display:flex;gap:8px}.langs button{border:1px solid var(--line);background:var(--card);color:var(--text);border-radius:999px;padding:9px 18px;font-weight:700;cursor:pointer}
.langs button.on{background:var(--accent);color:#08110d;border-color:transparent}
h1{font-size:clamp(28px,4.6vw,46px);margin:26px 0 4px;line-height:1.08}
.sub{color:var(--muted);font-size:17px;margin:0 0 18px}
.grid{display:grid;gap:18px}
.layout-folder .grid{grid-template-columns:1.25fr .75fr}
.layout-facade .grid{grid-template-columns:.85fr 1.15fr}
.layout-bunk .grid{grid-template-columns:1.35fr .65fr}
.layout-tent .grid{grid-template-columns:1.15fr .85fr}
@media(max-width:820px){.grid{grid-template-columns:1fr!important}}
.panel{background:var(--card);border:1px solid var(--line);border-radius:26px;padding:20px;backdrop-filter:blur(12px);min-width:0}
.heroSvg{width:100%;height:auto;display:block}
.big{font-size:clamp(44px,7vw,72px);font-weight:800;line-height:1;color:var(--accent)}
.heroName{font-size:22px;font-weight:700;margin-top:6px;overflow-wrap:anywhere}
.pill{display:inline-block;border:1px solid var(--line);border-radius:999px;padding:5px 13px;color:var(--muted);font-size:13px;margin:3px 4px 3px 0}
.pill.hot{background:var(--accent);color:#08110d;font-weight:700;border-color:transparent}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:12px;margin-top:14px}
.stat{background:rgba(0,0,0,.25);border:1px solid var(--line);border-radius:18px;padding:13px}
.stat small{color:var(--muted);display:block;text-transform:uppercase;letter-spacing:.06em;font-size:11px}
.stat b{font-size:26px}
.controls{display:flex;flex-wrap:wrap;gap:14px;align-items:center;margin:20px 0 6px}
.controls label{color:var(--muted);font-weight:600}
input[type=range]{accent-color:var(--accent);width:min(320px,70vw)}
.cards{display:grid;gap:14px;margin-top:14px}
.layout-folder .cards{grid-template-columns:repeat(auto-fit,minmax(230px,1fr))}
.layout-facade .cards{grid-template-columns:repeat(auto-fit,minmax(250px,1fr))}
.layout-bunk .cards{grid-template-columns:1fr}
.layout-tent .cards{grid-template-columns:repeat(auto-fit,minmax(220px,1fr))}
.card{text-align:left;background:var(--card);border:1px solid var(--line);color:var(--text);border-radius:22px;padding:17px;cursor:pointer;font:inherit;min-width:0}
.card:hover{border-color:var(--accent)}
.card.sel{outline:2px solid var(--accent);background:color-mix(in srgb,var(--accent) 14%,transparent)}
.card h3{margin:0 0 4px;font-size:18px;overflow-wrap:anywhere}
.card .sc{font-size:34px;font-weight:800;color:var(--accent)}
.bar{height:10px;border-radius:6px;background:rgba(255,255,255,.14);overflow:hidden;margin:9px 0}
.bar i{display:block;height:100%;background:linear-gradient(90deg,var(--accent),var(--accent2));border-radius:6px}
.card p{color:var(--muted);margin:4px 0}
table{width:100%;border-collapse:collapse}td{padding:8px 4px;border-bottom:1px solid var(--line);overflow-wrap:anywhere}
td:last-child{text-align:right;font-weight:700}
.flag{color:#fda4af}.ok{color:var(--accent)}
footer{color:var(--muted);margin-top:26px;font-size:14px}
.check{display:flex;flex-wrap:wrap;gap:8px}.check span{border:1px solid var(--line);border-radius:999px;padding:6px 13px}
.check .done{background:color-mix(in srgb,var(--accent) 26%,transparent);border-color:var(--accent)}
</style></head>
<body class="layout-bunk"><div class="wrap">
<header><div class="brand"><b>ARA 1820</b><span>Hostel and Guesthouse Planner</span><span class="pill hot" data-i="demoTag"></span></div>
<nav class="langs" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1>Hostel and Guesthouse Planner</h1><p class="sub" data-i="subtitle"></p>
<div class="grid">
<section class="panel"><svg viewBox="0 0 520 300" class="heroSvg" aria-hidden="true">
<g stroke="#fb923c" stroke-width="7" stroke-linecap="round">
<line x1="70" y1="40" x2="70" y2="262"/><line x1="450" y1="40" x2="450" y2="262"/>
<line x1="70" y1="118" x2="450" y2="118"/><line x1="70" y1="228" x2="450" y2="228"/></g>
<rect x="86" y="92" width="348" height="24" rx="12" fill="#fb923c" opacity=".9"/>
<rect x="86" y="202" width="348" height="24" rx="12" fill="#facc15" opacity=".85"/>
<rect x="96" y="70" width="74" height="26" rx="13" fill="#fff" opacity=".9"/>
<rect x="96" y="180" width="74" height="26" rx="13" fill="#fff" opacity=".75"/>
<g fill="#fff" opacity=".85"><circle cx="250" cy="80" r="13"/><circle cx="330" cy="80" r="13"/><circle cx="250" cy="190" r="13"/><circle cx="330" cy="190" r="13"/></g>
<path d="M478 44 a26 26 0 1 0 18 44 a20 20 0 1 1-18-44z" fill="#facc15"/>
<rect x="86" y="140" width="348" height="14" rx="7" fill="#ffffff" opacity=".18"/>
<rect x="86" y="140" width="252" height="14" rx="7" fill="#fb923c"/></svg>
<div class="big" id="heroScore">–</div><div class="heroName" id="heroName"></div>
<p class="sub" data-i="hint"></p></section>
<section class="panel"><h2 data-i="summary"></h2>
<div class="stats">
<div class="stat"><small data-i="options"></small><b id="stCount">–</b></div>
<div class="stat"><small data-i="avg"></small><b id="stAvg">–</b></div>
<div class="stat"><small data-i="best"></small><b id="stBest" style="font-size:19px">–</b></div>
</div><div id="extra"></div>
<div id="checkWrap" hidden><h3 data-i="checklist"></h3><div class="check" id="check"></div></div>
<h3 data-i="detail"></h3><table id="detail"></table>
<h3 data-i="flags"></h3><div id="flags"></div></section>
</div>
<div class="controls"><label for="maxPrice" data-i="maxPrice"></label>
<input type="range" id="maxPrice" min="0" max="1000" value="1000"><b id="maxVal"></b></div>
<main class="cards" id="cards"><p data-i="loading"></p></main>
<footer data-i="footer"></footer>
</div>
<script>
const I18N={en:{'score':'Score','best':'Best pick','options':'Options','avg':'Average score','hint':'Tap a card to inspect it in the hero panel.','detail':'Detail','flags':'Watch out','noFlags':'No warnings','summary':'Summary','loading':'Loading local demo…','footer':'Local only · 127.0.0.1 · no telemetry · fictional demo data','demoTag':'Deterministic offline demo','checklist':'Checklist','yes':'yes','no':'no','subtitle':'Bunk rows · quiet-hours planner','maxPrice':'Max bed price / night','m_price':'Bed / night','m_beds':'Beds in dorm','m_locker':'Locker','m_quiet':'Quiet hours','m_quiet_len':'Quiet length','m_curfew':'Curfew','m_rating':'Rating','m_distance':'Distance to center','m_kitchen':'Kitchen','m_cheapest':'Cheapest bed','m_with_locker':'With locker','f_no_locker':'No locker','f_big_dorm':'Big dorm (12+ beds)','f_early_curfew':'Early curfew','f_short_quiet':'Short quiet window (<7h)'},pt:{'score':'Pontuação','best':'Melhor escolha','options':'Opções','avg':'Pontuação média','hint':'Toque num cartão para inspecioná-lo no painel principal.','detail':'Detalhe','flags':'Atenção','noFlags':'Sem alertas','summary':'Resumo','loading':'Carregando demo local…','footer':'Somente local · 127.0.0.1 · sem telemetria · dados fictícios de demo','demoTag':'Demo offline determinística','checklist':'Lista de verificação','yes':'sim','no':'não','subtitle':'Fileiras de beliches · planejador de silêncio','maxPrice':'Preço máx. da cama / noite','m_price':'Cama / noite','m_beds':'Camas no dormitório','m_locker':'Armário','m_quiet':'Horário de silêncio','m_quiet_len':'Duração do silêncio','m_curfew':'Toque de recolher','m_rating':'Nota','m_distance':'Distância ao centro','m_kitchen':'Cozinha','m_cheapest':'Cama mais barata','m_with_locker':'Com armário','f_no_locker':'Sem armário','f_big_dorm':'Dormitório grande (12+ camas)','f_early_curfew':'Recolher cedo','f_short_quiet':'Silêncio curto (<7h)'},es:{'score':'Puntuación','best':'Mejor opción','options':'Opciones','avg':'Puntuación media','hint':'Toca una tarjeta para inspeccionarla en el panel principal.','detail':'Detalle','flags':'Atención','noFlags':'Sin avisos','summary':'Resumen','loading':'Cargando demo local…','footer':'Solo local · 127.0.0.1 · sin telemetría · datos ficticios de demo','demoTag':'Demo offline determinista','checklist':'Lista de verificación','yes':'sí','no':'no','subtitle':'Filas de literas · planificador de silencio','maxPrice':'Precio máx. de cama / noche','m_price':'Cama / noche','m_beds':'Camas en el dormitorio','m_locker':'Taquilla','m_quiet':'Horario de silencio','m_quiet_len':'Duración del silencio','m_curfew':'Toque de queda','m_rating':'Nota','m_distance':'Distancia al centro','m_kitchen':'Cocina','m_cheapest':'Cama más barata','m_with_locker':'Con taquilla','f_no_locker':'Sin taquilla','f_big_dorm':'Dormitorio grande (12+ camas)','f_early_curfew':'Toque de queda temprano','f_short_quiet':'Silencio corto (<7h)'}};
let lang=localStorage.getItem('ara1820-lang')||'en';
if(!I18N[lang])lang='en';
let DATA=null,sel=0;
function t(k){return (I18N[lang]&&I18N[lang][k])||I18N.en[k]||k;}
function esc(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;');}
function applyLang(){
 document.documentElement.lang=lang==='pt'?'pt-BR':lang;
 document.querySelectorAll('[data-i]').forEach(function(el){el.textContent=t(el.getAttribute('data-i'));});
 document.querySelectorAll('.langs button').forEach(function(b){b.classList.toggle('on',b.getAttribute('data-lang')===lang);});
 if(DATA)render();
}
document.querySelectorAll('.langs button').forEach(function(b){
 b.addEventListener('click',function(){lang=b.getAttribute('data-lang');localStorage.setItem('ara1820-lang',lang);applyLang();});
});
function metricRows(c){return c.metrics.map(function(m){return '<tr><td>'+esc(t('m_'+m[0]))+'</td><td>'+esc(m[1])+'</td></tr>';}).join('');}
function render(){
 const maxP=Number(document.getElementById('maxPrice').value);
 document.getElementById('maxVal').textContent=maxP>=1000?'∞':String(maxP);
 const cards=DATA.cards.filter(function(c){return c.price<=maxP;});
 document.getElementById('stCount').textContent=DATA.summary.count;
 document.getElementById('stAvg').textContent=DATA.summary.avg_score;
 document.getElementById('stBest').textContent=DATA.summary.best;
 document.getElementById('extra').innerHTML='<table>'+DATA.extra.map(function(m){return '<tr><td>'+esc(t('m_'+m[0]))+'</td><td>'+esc(m[1])+'</td></tr>';}).join('')+'</table>';
 const cw=document.getElementById('checkWrap');
 if(DATA.checklist&&DATA.checklist.length){cw.hidden=false;
  document.getElementById('check').innerHTML=DATA.checklist.map(function(c){return '<span class="'+(c[1]?'done':'')+'">'+(c[1]?'✓ ':'○ ')+esc(t('c_'+c[0]))+'</span>';}).join('');
 }else{cw.hidden=true;}
 if(sel>=cards.length)sel=0;
 const cur=cards[sel]||DATA.cards[0];
 document.getElementById('heroScore').textContent=cur.score;
 document.getElementById('heroName').textContent=cur.name+' · '+t('score');
 document.getElementById('detail').innerHTML=metricRows(cur);
 document.getElementById('flags').innerHTML=cur.flags.length?cur.flags.map(function(f){return '<p class="flag">⚠ '+esc(t('f_'+f))+'</p>';}).join(''):'<p class="ok">✓ '+esc(t('noFlags'))+'</p>';
 const win=document.getElementById('windows');
 if(win){let s='';for(let r=0;r<4;r++)for(let c=0;c<5;c++){const lit=(r*5+c)<Math.round(cur.score/5);
   s+='<rect x="'+(150+c*48)+'" y="'+(58+r*42)+'" width="32" height="28" rx="5" fill="'+(lit?'#fb923c':'rgba(255,255,255,.14)')+'"/>';}
  win.innerHTML=s;}
 document.getElementById('cards').innerHTML=cards.map(function(c,i){
  return '<button class="card'+(i===sel?' sel':'')+'" data-i2="'+i+'"><h3>'+esc(c.name)+'</h3>'+
  '<div class="sc">'+c.score+'</div><div class="bar"><i style="width:'+c.score+'%"></i></div>'+
  '<p>'+esc(c.headline)+'</p>'+(c.flags.length?'<p class="flag">⚠ '+c.flags.length+' · '+esc(t('flags'))+'</p>':'<p class="ok">✓ '+esc(t('noFlags'))+'</p>')+'</button>';
 }).join('');
 document.querySelectorAll('.card').forEach(function(el){el.addEventListener('click',function(){sel=Number(el.getAttribute('data-i2'));render();});});
}
document.getElementById('maxPrice').addEventListener('input',function(){sel=0;if(DATA)render();});
fetch('/api/demo').then(function(r){return r.json();}).then(function(d){DATA=d;
 const mx=Math.max.apply(null,d.cards.map(function(c){return c.price;}));
 const sl=document.getElementById('maxPrice');sl.max=Math.ceil(mx);sl.value=Math.ceil(mx);
 applyLang();});
applyLang();
</script></body></html>
`

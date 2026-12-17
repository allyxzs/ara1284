package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1284 — Meeting Simulator</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(920px 540px at 10% -12%,#78350f,transparent),radial-gradient(780px 520px at 112% 110%,#451a03,transparent),#160d04;color:#fff7e6}
.wrap{max-width:1220px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(245,158,11,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fde68a;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#f59e0b,#b45309);color:#2a1602}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#e8cf9f;max-width:780px;line-height:1.55}
.layout{display:grid;grid-template-columns:minmax(300px,460px) 1fr;gap:18px;margin-top:22px}
@media(max-width:880px){.layout{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(245,158,11,.28);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.slider{margin:18px 0}.slider label{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;font-weight:700}
.slider output{color:#fbbf24;font-size:20px}
input[type=range]{width:100%;accent-color:#f59e0b;height:32px}
.big{font-size:clamp(42px,7vw,68px);font-weight:900;line-height:1;color:#fbbf24}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:12px;margin-top:16px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(245,158,11,.25);border-radius:20px;padding:14px}
.kpi b{font-size:28px;display:block}.kpi span{color:#e8cf9f;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.alt{margin-top:14px}.alt .bar{height:16px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;margin-top:6px}
.alt .bar i{display:block;height:100%;background:linear-gradient(90deg,#f59e0b,#fde68a);transition:width .3s}
.alt .lab{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #f59e0b}
.tag{display:inline-block;border-radius:999px;padding:2px 12px;font-size:12px;font-weight:900;background:#78350f;color:#fde68a}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(245,158,11,.35);background:#1c1206;color:#fff7e6;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:900;background:linear-gradient(90deg,#f59e0b,#b45309);color:#2a1602;cursor:pointer;margin-top:12px}
.note{color:#d9bc82;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1284</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="layout">
<section class="card"><h2 data-i18n="sliders"></h2>
<div class="slider"><label><span data-i18n="participants"></span><output id="o-people">12</output></label><input type="range" id="s-people" min="2" max="40" step="1" value="12"></div>
<div class="slider"><label><span data-i18n="duration"></span><output id="o-dur">60 min</output></label><input type="range" id="s-dur" min="15" max="180" step="15" value="60"></div>
<div class="slider"><label><span data-i18n="rate"></span><output id="o-rate">70</output></label><input type="range" id="s-rate" min="10" max="200" step="5" value="70"></div>
<div class="slider"><label><span data-i18n="freq"></span><output id="o-freq">4</output></label><input type="range" id="s-freq" min="1" max="22" step="1" value="4"></div>
<div class="slider"><label><span data-i18n="value"></span><output id="o-value">5</output></label><input type="range" id="s-value" min="0" max="10" step="1" value="5"></div>
<div class="slider"><label><span data-i18n="asyncpct"></span><output id="o-async">50%</output></label><input type="range" id="s-async" min="0" max="100" step="5" value="50"></div>
<p class="note" data-i18n="modelnote"></p></section>
<main>
<section class="card"><span data-i18n="annualcost"></span><div class="big" id="annual">–</div>
<div class="kpis">
<div class="kpi"><span data-i18n="permeeting"></span><b id="k-per">–</b></div>
<div class="kpi"><span data-i18n="personhours"></span><b id="k-hours">–</b></div>
<div class="kpi"><span data-i18n="verdict"></span><b id="k-verdict">–</b></div></div>
<h2 data-i18n="alternatives"></h2><div id="alts"></div></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="board"></h2><div id="rows"></div></section>
</main></div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
en:{title:"Meeting Simulator",subtitle:"Drag the sliders and watch what a meeting really costs per year — then compare shortening it, trimming the room or replacing part of it with async writing. Private and offline.",sliders:"Cost sliders",participants:"Participants",duration:"Duration",rate:"Loaded cost / person-hour",freq:"Occurrences / month",value:"Perceived value (0–10)",asyncpct:"Replaceable by async",modelnote:"Model: cost = people × (duration + prep) × rate + room. Shorten = −25% duration (min 15 min), trim = room at 70% (min 2), async write-up costs 20% of a live occurrence.",annualcost:"Annual cost of this meeting",permeeting:"Per meeting",personhours:"Person-hours / year",verdict:"Verdict",alternatives:"Alternatives — annual saving",board:"Demo scenarios by annual cost",try:"Simulate your scenarios",tryhint:"Paste JSON like the example ({scenarios:[...]}) and simulate locally; the board above updates.",run:"Simulate",limits:"Honest limits: a local cost simulator using the rates and value scores you provide. It is not accounting, payroll or financial advice, and a cheap meeting can still be the wrong meeting.",ok:"Simulation updated.",err:"Invalid JSON or scenarios.",shorten:"Shorten 25%",trim:"Trim room to 70%",async:"Go async",keep:"keep",shrink:"shrink",kill:"kill",saving:"saves",peryear:"/yr",best:"best"},
pt:{title:"Simulador de Reuniões",subtitle:"Arraste os sliders e veja quanto uma reunião realmente custa por ano — depois compare encurtar, enxugar a sala ou trocar parte por escrita assíncrona. Privado e offline.",sliders:"Sliders de custo",participants:"Participantes",duration:"Duração",rate:"Custo carregado / pessoa-hora",freq:"Ocorrências / mês",value:"Valor percebido (0–10)",asyncpct:"Substituível por async",modelnote:"Modelo: custo = pessoas × (duração + preparo) × taxa + sala. Encurtar = −25% de duração (mín. 15 min), enxugar = sala a 70% (mín. 2), escrita async custa 20% de uma ocorrência ao vivo.",annualcost:"Custo anual desta reunião",permeeting:"Por reunião",personhours:"Pessoas-hora / ano",verdict:"Veredito",alternatives:"Alternativas — economia anual",board:"Cenários demo por custo anual",try:"Simule seus cenários",tryhint:"Cole JSON como o exemplo ({scenarios:[...]}) e simule localmente; o quadro acima atualiza.",run:"Simular",limits:"Limites honestos: simulador local de custo com as taxas e notas de valor que você fornece. Não é contabilidade, folha de pagamento nem recomendação financeira, e reunião barata ainda pode ser a reunião errada.",ok:"Simulação atualizada.",err:"JSON ou cenários inválidos.",shorten:"Encurtar 25%",trim:"Enxugar sala a 70%",async:"Ir para async",keep:"manter",shrink:"encolher",kill:"eliminar",saving:"economiza",peryear:"/ano",best:"melhor"},
es:{title:"Simulador de Reuniones",subtitle:"Mueve los controles y mira cuánto cuesta de verdad una reunión al año — luego compara acortarla, recortar la sala o reemplazar parte por escritura asíncrona. Privado y sin conexión.",sliders:"Controles de costo",participants:"Participantes",duration:"Duración",rate:"Costo cargado / persona-hora",freq:"Ocurrencias / mes",value:"Valor percibido (0–10)",asyncpct:"Reemplazable por async",modelnote:"Modelo: costo = personas × (duración + preparación) × tarifa + sala. Acortar = −25% de duración (mín. 15 min), recortar = sala al 70% (mín. 2), la escritura async cuesta 20% de una ocurrencia en vivo.",annualcost:"Costo anual de esta reunión",permeeting:"Por reunión",personhours:"Personas-hora / año",verdict:"Veredicto",alternatives:"Alternativas — ahorro anual",board:"Escenarios demo por costo anual",try:"Simula tus escenarios",tryhint:"Pega JSON como el ejemplo ({scenarios:[...]}) y simula localmente; el tablero de arriba se actualiza.",run:"Simular",limits:"Límites honestos: simulador local de costo con las tarifas y notas de valor que aportas. No es contabilidad, nómina ni asesoría financiera, y una reunión barata puede seguir siendo la reunión equivocada.",ok:"Simulación actualizada.",err:"JSON o escenarios no válidos.",shorten:"Acortar 25%",trim:"Recortar sala al 70%",async:"Pasar a async",keep:"mantener",shrink:"reducir",kill:"eliminar",saving:"ahorra",peryear:"/año",best:"mejor"}};
let lang=localStorage.getItem("ara1284-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
const fmt=n=>Math.round(n).toLocaleString(lang==="en"?"en-US":lang==="pt"?"pt-BR":"es-ES");
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 simulate(); if(data)renderBoard();}
function val(id){return +document.getElementById(id).value;}
function simulate(){const t=I18N[lang],people=val("s-people"),dur=val("s-dur"),rate=val("s-rate"),freq=val("s-freq"),value=val("s-value"),asyncPct=val("s-async");
 document.getElementById("o-people").textContent=people;
 document.getElementById("o-dur").textContent=dur+" min";
 document.getElementById("o-rate").textContent=rate;
 document.getElementById("o-freq").textContent=freq;
 document.getElementById("o-value").textContent=value;
 document.getElementById("o-async").textContent=asyncPct+"%";
 const per=people*dur/60*rate,annual=per*freq*12;
 document.getElementById("annual").textContent=fmt(annual);
 document.getElementById("k-per").textContent=fmt(per);
 document.getElementById("k-hours").textContent=fmt(people*dur/60*freq*12);
 const verdict=value<3?"kill":asyncPct>=60?"async":(people>8||dur>60||value<6)?"shrink":"keep";
 document.getElementById("k-verdict").textContent=t[verdict];
 const shortDur=Math.max(15,Math.round(dur*0.75)),trimPeople=Math.max(2,Math.ceil(people*0.7));
 const alts=[["shorten",annual-people*shortDur/60*rate*freq*12],["trim",annual-trimPeople*dur/60*rate*freq*12],["async",annual*0.8*asyncPct/100]];
 const max=Math.max(1,...alts.map(a=>a[1]));
 document.getElementById("alts").innerHTML=alts.map(a=>'<div class="alt"><div class="lab"><strong>'+t[a[0]]+'</strong><span>'+t.saving+' '+fmt(a[1])+t.peryear+'</span></div><div class="bar"><i style="width:'+(a[1]/max*100)+'%"></i></div></div>').join("");}
function renderBoard(){const t=I18N[lang];
 document.getElementById("rows").innerHTML=data.reports.map(r=>'<div class="row"><strong>'+esc(r.name)+'</strong><span>'+fmt(r.annual_cost)+t.peryear+' · '+r.person_hours_year+' h · <span class="tag">'+t[r.verdict]+'</span> · '+t.best+': '+t[r.best_alternative]+' ('+t.saving+' '+fmt(r.best_saving_year)+')</span></div>').join("");}
["s-people","s-dur","s-rate","s-freq","s-value","s-async"].forEach(id=>document.getElementById(id).addEventListener("input",simulate));
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1284-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/simulate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); renderBoard(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({scenarios:[{name:"Weekly product sync",participants:6,duration_min:45,hourly_rate:60,frequency_month:4.33,prep_min:10,room_cost:0,value_score:8,async_replace_pct:25}]},null,2);
apply();
</script></body></html>`

package main

const pagina = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Ocean Laboratory · ARA 1014</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(1000px 500px at 80% -10%,#38bdf833,transparent),#041210;color:#eef2ff}
.wrap{max-width:1120px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(28px,5vw,52px);margin:4px 0}.slogan{color:#c7d2fe;max-width:640px}
.pill{display:inline-block;padding:6px 12px;border:1px solid #2dd4bf88;border-radius:999px;color:#2dd4bf;font-weight:700}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button,.btn{background:#ffffff14;color:#fff;border:1px solid #ffffff33;border-radius:999px;padding:9px 16px;cursor:pointer;font-weight:700}
.langs button[aria-pressed="true"],.btn{background:linear-gradient(90deg,#2dd4bf,#38bdf8);color:#081018;border:0}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(240px,100%),1fr));gap:16px;margin-top:18px}
.card{background:linear-gradient(160deg,#ffffff17,#ffffff08);border:1px solid #ffffff24;border-radius:22px;padding:18px;backdrop-filter:blur(10px);box-shadow:0 18px 40px #0008;overflow-wrap:anywhere}
.big{font-size:42px;font-weight:900;color:#2dd4bf}label{display:block;margin:10px 0 4px;color:#cbd5e1}
input{width:100%;padding:11px;border-radius:12px;border:1px solid #ffffff33;background:#0008;color:#fff}
.hero{margin-top:18px;border-radius:26px;padding:20px;border:1px solid #2dd4bf55;background:linear-gradient(140deg,#2dd4bf22,#ffffff08 55%,#38bdf822);overflow:hidden}
.dot{width:16px;height:16px;border-radius:50%;display:inline-block}.muted{color:#aeb9d4}footer{margin:24px 0;color:#93a4c4}
svg{max-width:100%;height:auto}button.card{text-align:left;color:inherit;cursor:pointer;font:inherit;width:100%}
</style></head><body><div class="wrap">
<header><div><span class="pill">ARA 1014 · 10140</span><h1 id="title"></h1><p class="slogan" id="slogan"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><h2 id="heroTitle"></h2><div id="chart"></div><label data-i18n="co2" for="co2"></label><input id="co2" type="range" min="280" max="900" value="560"><label data-i18n="temp" for="temperatura"></label><input id="temperatura" type="range" min="0" max="5" step="0.1" value="2"><label data-i18n="years" for="anos"></label><input id="anos" type="range" min="10" max="100" step="10" value="50"><p><button class="btn" id="run" data-i18n="run"></button></p></section>
<main id="out" class="grid"></main>
<footer><p id="local"></p><p id="limits"></p></footer></div>
<script>
const I18N={"en": {"title": "Ocean Laboratory", "slogan": "Simulate CO₂, warming, pH and sea level in a local tank.", "run": "Run simulation", "co2": "CO₂ (ppm)", "temp": "Warming (°C)", "years": "Years", "ph": "Final pH", "sea": "Sea-level rise (mm)", "curve": "pH & sea-level curve", "local": "Local & private · 127.0.0.1 only · no external network", "limits": "Simplified educational model; not a climate forecast.", "demo": "Demo scenario", "tank": "Ocean tank"}, "pt": {"title": "Laboratório de Oceanos", "slogan": "Simule CO₂, aquecimento, pH e nível do mar num tanque local.", "run": "Executar simulação", "co2": "CO₂ (ppm)", "temp": "Aquecimento (°C)", "years": "Anos", "ph": "pH final", "sea": "Elevação do mar (mm)", "curve": "Curva de pH e nível do mar", "local": "Local e privado · só 127.0.0.1 · sem rede externa", "limits": "Modelo educacional simplificado; não é previsão climática.", "demo": "Cenário da demo", "tank": "Tanque oceânico"}, "es": {"title": "Laboratorio de Océanos", "slogan": "Simula CO₂, calentamiento, pH y nivel del mar en un tanque local.", "run": "Ejecutar simulación", "co2": "CO₂ (ppm)", "temp": "Calentamiento (°C)", "years": "Años", "ph": "pH final", "sea": "Subida del mar (mm)", "curve": "Curva de pH y nivel del mar", "local": "Local y privado · solo 127.0.0.1 · sin red externa", "limits": "Modelo educativo simplificado; no es un pronóstico climático.", "demo": "Escenario de la demo", "tank": "Tanque oceánico"}};
const DEMO={"agente": "ara1014", "referencia": "2026-12-17", "entrada": {"co2": 560, "temperatura": 2.0, "anos": 50}};
let lang=localStorage.getItem("ara1014-lang")||"en"; if(!I18N[lang])lang="en";
const t=k=>I18N[lang][k]||k; const esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
function chrome(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.title=t("title")+" · ARA 1014";
 for(const id of["title","slogan","local","limits"])document.getElementById(id).textContent=t(id);
 document.querySelectorAll("[data-lang]").forEach(b=>b.setAttribute("aria-pressed",b.dataset.lang===lang));
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1014-lang",lang);chrome();render(window._data||DEMO);});
function sim(e){const pts=[];for(let y=0;y<=e.anos;y+=Math.max(1,Math.round(e.anos/10))){const f=y/e.anos;
 const ph=Math.round((8.1-0.35*Math.log2(e.co2/280)*f-0.02*e.temperatura*f)*1000)/1000;
 const sea=Math.round(y*(1.5+2.2*e.temperatura)*10)/10;pts.push({ano:y,ph,marMm:sea});}
 return{entrada:e,serie:pts,phFinal:pts[pts.length-1].ph,marFinalMm:pts[pts.length-1].marMm};}
function render(d){const r=d.serie?d:sim(d.entrada||DEMO.entrada);window._data=r;
 document.getElementById('heroTitle').textContent=t('tank')+' · '+t('curve');
 const pts=r.serie.map((p,i)=>${20+i*56},${150-(p.ph-7.4)*160}).join(' ');
 document.getElementById('chart').innerHTML=<svg viewBox="0 0 600 180" role="img"><polyline points="${pts}" fill="none" stroke="#2dd4bf" stroke-width="4"/>${r.serie.map((p,i)=><circle cx="${20+i*56}" cy="${150-(p.ph-7.4)*160}" r="5" fill="#38bdf8"/>).join('')}</svg>;
 document.getElementById('out').innerHTML=<article class="card"><p>${t('ph')}</p><div class="big">${r.phFinal}</div></article><article class="card"><p>${t('sea')}</p><div class="big">${r.marFinalMm}</div></article>+
  r.serie.map(p=><article class="card"><h2>${p.ano} ${t('years')}</h2><p>pH ${p.ph}<br>${p.marMm} mm</p></article>).join('');}
document.getElementById('run').onclick=async()=>{const e={co2:+document.getElementById('co2').value,temperatura:+document.getElementById('temperatura').value,anos:+document.getElementById('anos').value};
 try{const r=await fetch('/api/simular',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(e)});render(await r.json());}catch(err){render(sim(e));}};
chrome();render(DEMO);
fetch("/api/demo").then(r=>r.json()).then(d=>{window._data=d;render(d);}).catch(()=>{});
</script></body></html>
`

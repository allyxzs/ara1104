package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1104 — Healthy Sleep Plan</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#3b2a6e,transparent),radial-gradient(820px 520px at 112% 112%,#0b3a4a,transparent),#0d0a1f;color:#efeaff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#d8ccff;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a78bfa,#22d3ee);color:#170f33}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#b8aee0;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38);margin-top:18px}
.grid{display:grid;grid-template-columns:minmax(280px,380px) 1fr;gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
label{display:block;color:#b8aee0;font-size:13px;text-transform:uppercase;letter-spacing:.07em;margin:14px 0 6px}
input{width:100%;border-radius:14px;border:1px solid rgba(255,255,255,.2);background:#171233;color:#efeaff;padding:11px 14px;font-size:16px;color-scheme:dark}
input[type=range]{padding:0;accent-color:#a78bfa}
.pair{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:linear-gradient(90deg,#a78bfa,#22d3ee);color:#170f33;cursor:pointer;margin-top:18px;width:100%}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.05);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block}.kpi span{color:#b8aee0;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.stairs{display:flex;align-items:flex-end;gap:8px;overflow-x:auto;padding:18px 4px 4px;min-height:300px}
.step{flex:1 0 86px;border-radius:16px 16px 8px 8px;background:linear-gradient(180deg,rgba(167,139,250,.85),rgba(34,211,238,.55));border:1px solid rgba(255,255,255,.35);padding:10px 8px;color:#170f33;text-align:center;transition:height .5s}
.step small{display:block;font-weight:700;opacity:.75}
.step b{display:block;font-size:17px}
.step .wk{font-size:12px;font-weight:800;text-transform:uppercase;letter-spacing:.06em}
.step.goal{outline:3px solid #22d3ee;box-shadow:0 0 22px rgba(34,211,238,.55)}
.chips{display:flex;flex-wrap:wrap;gap:9px}
.chip{border-radius:999px;padding:8px 14px;background:rgba(167,139,250,.16);border:1px solid rgba(167,139,250,.5);font-size:14px}
.chip.warn{background:rgba(34,211,238,.12);border-color:rgba(34,211,238,.5)}
.note{color:#a99bd8;font-size:14px;line-height:1.6;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1104</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="build"></h2>
<div class="pair"><div><label data-i18n="curbed"></label><input type="time" id="curbed" value="01:30"></div>
<div><label data-i18n="curwake"></label><input type="time" id="curwake" value="09:00"></div></div>
<div class="pair"><div><label data-i18n="tgtbed"></label><input type="time" id="tgtbed" value="23:00"></div>
<div><label data-i18n="tgtwake"></label><input type="time" id="tgtwake" value="06:30"></div></div>
<label><span data-i18n="pace"></span>: <strong id="paceval">15</strong> <span data-i18n="paceunit"></span></label>
<input type="range" id="pace" min="5" max="60" step="5" value="15">
<label data-i18n="startdate"></label><input type="date" id="startdate" value="2026-12-21">
<button class="btn" id="run" data-i18n="build"></button>
<p id="msg" class="note"></p></section>
<section class="card"><h2 data-i18n="staircase"></h2>
<div class="kpis">
<div class="kpi"><span data-i18n="weeks"></span><b id="k-weeks">–</b></div>
<div class="kpi"><span data-i18n="shift"></span><b id="k-shift">–</b></div>
<div class="kpi"><span data-i18n="window"></span><b id="k-window">–</b></div>
<div class="kpi"><span data-i18n="completes"></span><b id="k-done" style="font-size:22px">–</b></div></div>
<div class="stairs" id="stairs"></div>
<h3 data-i18n="milestones"></h3><div class="chips" id="miles"></div>
<h3 data-i18n="warnings"></h3><div class="chips" id="warns"></div>
</section></div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Healthy Sleep Plan",subtitle:"Climb a lavender-to-cyan staircase: bedtime and wake time move a few minutes each week until your target schedule — gradual, private and offline.",staircase:"Your weekly staircase",curbed:"Current bedtime",curwake:"Current wake time",tgtbed:"Target bedtime",tgtwake:"Target wake time",pace:"Pace",paceunit:"min / week",startdate:"Start date",build:"Build my plan",weeks:"Weeks",shift:"Total shift",window:"Target sleep window",completes:"Plan completes",milestones:"Milestones",warnings:"Arithmetic notes",week:"Week",bed:"bed",wake:"wake",target:"target reached",limits:"Honest limits: this tool only does arithmetic on the sleep window you declare. It does not measure your sleep, does not diagnose sleep disorders and does not replace a health professional. If you have persistent sleep problems, snoring with breathing pauses, or excessive daytime sleepiness, seek medical care.",ok:"Plan updated.",err:"Check the times, pace (5–60) and start date.",start:"plan starts",halfway:"halfway there",bedtime_target:"bedtime target reached",wake_target:"wake target reached",complete:"plan complete",already_on_target:"already on target — maintenance week",big_shift:"large total shift: expect many weeks",fast_pace:"fast pace: consider a gentler step",short_window:"declared window under 7h on one side",long_window:"declared window over 9h30 on one side",nowarnings:"no arithmetic notes"},
pt:{title:"Plano de Sono Saudável",subtitle:"Suba uma escada do lavanda ao ciano: hora de dormir e de acordar avançam alguns minutos por semana até o horário-alvo — gradual, privado e offline.",staircase:"Sua escada semanal",curbed:"Hora atual de dormir",curwake:"Hora atual de acordar",tgtbed:"Hora-alvo de dormir",tgtwake:"Hora-alvo de acordar",pace:"Ritmo",paceunit:"min / semana",startdate:"Data de início",build:"Montar meu plano",weeks:"Semanas",shift:"Deslocamento total",window:"Janela-alvo de sono",completes:"Plano termina em",milestones:"Marcos",warnings:"Notas aritméticas",week:"Semana",bed:"dormir",wake:"acordar",target:"alvo atingido",limits:"Limites honestos: esta ferramenta só faz aritmética sobre a janela de sono que você declara. Ela não mede seu sono, não diagnostica distúrbios do sono e não substitui um profissional de saúde. Se você tem problemas persistentes de sono, ronco com pausas na respiração ou sonolência excessiva durante o dia, procure atendimento médico.",ok:"Plano atualizado.",err:"Confira os horários, o ritmo (5–60) e a data de início.",start:"plano começa",halfway:"metade do caminho",bedtime_target:"alvo de dormir atingido",wake_target:"alvo de acordar atingido",complete:"plano completo",already_on_target:"já no alvo — semana de manutenção",big_shift:"deslocamento total grande: espere muitas semanas",fast_pace:"ritmo rápido: considere um degrau mais suave",short_window:"janela declarada abaixo de 7h em um dos lados",long_window:"janela declarada acima de 9h30 em um dos lados",nowarnings:"sem notas aritméticas"},
es:{title:"Plan de Sueño Saludable",subtitle:"Sube una escalera del lavanda al cian: la hora de dormir y de despertar avanzan unos minutos cada semana hasta tu horario objetivo — gradual, privado y sin conexión.",staircase:"Tu escalera semanal",curbed:"Hora actual de dormir",curwake:"Hora actual de despertar",tgtbed:"Hora objetivo de dormir",tgtwake:"Hora objetivo de despertar",pace:"Ritmo",paceunit:"min / semana",startdate:"Fecha de inicio",build:"Crear mi plan",weeks:"Semanas",shift:"Desplazamiento total",window:"Ventana objetivo de sueño",completes:"El plan termina",milestones:"Hitos",warnings:"Notas aritméticas",week:"Semana",bed:"dormir",wake:"despertar",target:"objetivo alcanzado",limits:"Límites honestos: esta herramienta solo hace aritmética sobre la ventana de sueño que declaras. No mide tu sueño, no diagnostica trastornos del sueño y no sustituye a un profesional de la salud. Si tienes problemas persistentes de sueño, ronquidos con pausas respiratorias o somnolencia diurna excesiva, busca atención médica.",ok:"Plan actualizado.",err:"Revisa los horarios, el ritmo (5–60) y la fecha de inicio.",start:"el plan comienza",halfway:"mitad del camino",bedtime_target:"objetivo de dormir alcanzado",wake_target:"objetivo de despertar alcanzado",complete:"plan completo",already_on_target:"ya en el objetivo — semana de mantenimiento",big_shift:"desplazamiento total grande: espera muchas semanas",fast_pace:"ritmo rápido: considera un paso más suave",short_window:"ventana declarada menor de 7h en un lado",long_window:"ventana declarada mayor de 9h30 en un lado",nowarnings:"sin notas aritméticas"}};
let lang=localStorage.getItem("ara1104-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-weeks").textContent=d.weeks;
 document.getElementById("k-shift").textContent=(d.bed_shift_total_min>0?"+":"")+d.bed_shift_total_min+" min";
 document.getElementById("k-window").textContent=Math.floor(d.target_duration_min/60)+"h"+String(d.target_duration_min%60).padStart(2,"0");
 document.getElementById("k-done").textContent=d.completion_date;
 document.getElementById("stairs").innerHTML=d.steps.map(s=>{
  const h=120+Math.round(s.progress_percent*1.5);
  return '<div class="step'+(s.is_target?" goal":"")+'" style="height:'+h+'px"><span class="wk">'+t.week+" "+s.week+'</span><small>'+s.start_date+'</small><b>'+s.bedtime+'</b><small>'+t.bed+'</small><b>'+s.wake+'</b><small>'+t.wake+" · "+s.progress_percent+"%"+(s.is_target?" · "+t.target:"")+'</small></div>';}).join("");
 document.getElementById("miles").innerHTML=d.milestones.map(m=>'<span class="chip">'+t[m.code]+" · "+t.week+" "+m.week+" · "+m.date+"</span>").join("");
 document.getElementById("warns").innerHTML=(d.warnings.length?d.warnings.map(w=>'<span class="chip warn">'+t[w]+"</span>").join(""):'<span class="chip warn">'+t.nowarnings+"</span>");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1104-lang",lang);apply();});
document.getElementById("pace").oninput=e=>document.getElementById("paceval").textContent=e.target.value;
document.getElementById("run").onclick=async()=>{try{
 const body={current_bedtime:document.getElementById("curbed").value,current_wake:document.getElementById("curwake").value,
 target_bedtime:document.getElementById("tgtbed").value,target_wake:document.getElementById("tgtwake").value,
 pace_min_per_week:Number(document.getElementById("pace").value),start_date:document.getElementById("startdate").value};
 const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>`

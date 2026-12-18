package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Corn and Maize Traditions · ara1948</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 520px at 88% -10%,#22d3ee33,transparent),radial-gradient(700px 420px at -10% 90%,#facc1522,transparent),#0b0f17;color:#e8edf5;min-height:100vh}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}h1{font-size:clamp(25px,4.2vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#22d3ee}.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px);max-width:720px}.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}.langs button.on{background:#22d3ee;color:#0b0f17}main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}.card{background:linear-gradient(160deg,#16202fee,#101826ee);border:1px solid #26344c;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#22d3ee;font-weight:800;margin:8px 0 0;font-size:17px}.form{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:14px}label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.05em}input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}input[type=checkbox]{width:26px;height:26px;accent-color:#22d3ee}.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}button.go{background:#22d3ee;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}button.ghost{background:transparent;color:#22d3ee;border:1.5px solid #22d3ee;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}.note{margin-top:16px;background:#22d3ee14;border:1px solid #22d3ee55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px;text-align:left}h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(165px,1fr));gap:12px}.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px;overflow-wrap:anywhere}.stat b{display:block;font-size:23px;color:#22d3ee}.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.05em;font-weight:700}.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}.wrap{display:grid;grid-template-columns:190px 1fr;gap:20px}.hero{border-radius:90px 90px 18px 18px;padding-top:34px}.card{border-radius:22px}@media(max-width:700px){.wrap{grid-template-columns:1fr}.hero{border-radius:34px}}
</style></head><body>
<header><div><h1><span class="num">ara1948</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 230" width="320" height="230" role="img" aria-label="corn husk bundle"><path d="M118 210 q-58-84-30-168 q44 62 44 150z M202 210 q58-84 30-168 q-44 62-44 150z" fill="#22d3ee" opacity=".55"/><rect x="128" y="26" width="64" height="150" rx="30" fill="#171a08" stroke="#facc15" stroke-width="4"/><g fill="#facc15"><circle cx="146" cy="56" r="7"/><circle cx="168" cy="56" r="7"/><circle cx="146" cy="82" r="7"/><circle cx="168" cy="82" r="7"/><circle cx="146" cy="108" r="7"/><circle cx="168" cy="108" r="7"/><circle cx="146" cy="134" r="7"/><circle cx="168" cy="134" r="7"/></g><path d="M104 176 h112" stroke="#22d3ee" stroke-width="10" stroke-linecap="round"/><path d="M132 186 l-14 30 M188 186 l14 30" stroke="#22d3ee" stroke-width="7" stroke-linecap="round"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px;border-radius:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Corn and Maize Traditions", "subtitle": "From pamonha to polenta: corn dishes tied in a husk bundle.", "hero": "A bundle of husks, tied for the pot", "run": "Tie the bundle", "result": "Bundle contents", "note": "Fresh green corn is seasonal and sweetest the day it is picked; dry cornmeal dishes keep all year. Husks must be washed before wrapping.", "demo": "Load demo", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_dish": "Tradition", "f_servings": "Servings", "f_sugar_level": "Sugar level (0-3)", "opt_pamonha": "Pamonha", "opt_curau": "Curau", "opt_polenta": "Polenta", "opt_angu": "Angu", "opt_cuscuz_milho": "Cuscuz de milho", "opt_bolo_milho": "Bolo de milho", "opt_milho_cozido": "Milho cozido", "opt_pipoca": "Pipoca (popcorn)", "r_dish": "Tradition", "r_origin": "Origin", "r_servings": "Servings", "r_corn_kg": "Corn (kg)", "r_ears": "Ears of corn", "r_husks": "Husks needed", "r_ingredients_g": "Ingredients (g)", "r_time_min": "Time (min)", "r_warnings": "Warnings", "w_fresh_season": "Fresh-corn dish: best in green-corn season; frozen kernels change texture.", "w_wash_husks": "Wash and scald husks before wrapping; discard moldy ones.", "w_stir_polenta": "Stir polenta/angu constantly at the start to avoid lumps and splashes.", "w_no_sugar": "Sugar level 0: savory version; salt and cheese carry the flavor."}, "pt": {"title": "Corn and Maize Traditions", "subtitle": "Da pamonha à polenta: pratos de milho amarrados num feixe de palha.", "hero": "Um feixe de palhas, amarrado para a panela", "run": "Amarrar o feixe", "result": "Conteúdo do feixe", "note": "Milho verde é de estação e mais doce no dia da colheita; pratos de fubá duram o ano todo. Palhas devem ser lavadas antes de embalar.", "demo": "Carregar demo", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_dish": "Tradição", "f_servings": "Porções", "f_sugar_level": "Nível de açúcar (0-3)", "opt_pamonha": "Pamonha", "opt_curau": "Curau", "opt_polenta": "Polenta", "opt_angu": "Angu", "opt_cuscuz_milho": "Cuscuz de milho", "opt_bolo_milho": "Bolo de milho", "opt_milho_cozido": "Milho cozido", "opt_pipoca": "Pipoca", "r_dish": "Tradição", "r_origin": "Origem", "r_servings": "Porções", "r_corn_kg": "Milho (kg)", "r_ears": "Espigas", "r_husks": "Palhas necessárias", "r_ingredients_g": "Ingredientes (g)", "r_time_min": "Tempo (min)", "r_warnings": "Alertas", "w_fresh_season": "Prato de milho verde: melhor na estação; milho congelado muda a textura.", "w_wash_husks": "Lave e escalde as palhas antes de embalar; descarte as mofadas.", "w_stir_polenta": "Mexa polenta/angu sem parar no começo para evitar grumos e respingos.", "w_no_sugar": "Açúcar 0: versão salgada; sal e queijo seguram o sabor."}, "es": {"title": "Corn and Maize Traditions", "subtitle": "De la pamonha a la polenta: platos de maíz atados en un manojo de hojas.", "hero": "Un manojo de hojas, atado para la olla", "run": "Atar el manojo", "result": "Contenido del manojo", "note": "El maíz tierno es de temporada y más dulce el día de la cosecha; los platos de harina duran todo el año. Las hojas deben lavarse antes de envolver.", "demo": "Cargar demo", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_dish": "Tradición", "f_servings": "Porciones", "f_sugar_level": "Nivel de azúcar (0-3)", "opt_pamonha": "Pamonha", "opt_curau": "Curau", "opt_polenta": "Polenta", "opt_angu": "Angu", "opt_cuscuz_milho": "Cuscuz de milho", "opt_bolo_milho": "Bolo de milho", "opt_milho_cozido": "Milho cozido", "opt_pipoca": "Pipoca (palomitas)", "r_dish": "Tradición", "r_origin": "Origen", "r_servings": "Porciones", "r_corn_kg": "Maíz (kg)", "r_ears": "Mazorcas", "r_husks": "Hojas necesarias", "r_ingredients_g": "Ingredientes (g)", "r_time_min": "Tiempo (min)", "r_warnings": "Avisos", "w_fresh_season": "Plato de maíz tierno: mejor en temporada; el congelado cambia la textura.", "w_wash_husks": "Lava y escalda las hojas antes de envolver; descarta las mohosas.", "w_stir_polenta": "Revuelve polenta/angu sin parar al inicio para evitar grumos y salpicaduras.", "w_no_sugar": "Azúcar 0: versión salada; la sal y el queso sostienen el sabor."}};
var FIELDS=[{"id": "dish", "type": "select", "options": ["pamonha", "curau", "polenta", "angu", "cuscuz_milho", "bolo_milho", "milho_cozido", "pipoca"], "default": "pamonha"}, {"id": "servings", "type": "number", "options": null, "default": 12}, {"id": "sugar_level", "type": "number", "options": null, "default": 2}];
var lang=localStorage.getItem("ara1948-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
      inp.value=fd.default;
    }else if(fd.type==="checkbox"){inp=document.createElement("input");inp.type="checkbox";inp.checked=!!fd.default;
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";inp.value=fd.default;}
    inp.id="in-"+fd.id;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);
    if(el)vals[fd.id]=fd.type==="checkbox"?el.checked:el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined){var el=document.getElementById("in-"+fd.id);
    if(fd.type==="checkbox")el.checked=vals[fd.id];else el.value=vals[fd.id];}});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){
    if(x&&typeof x==="object")return Object.keys(x).map(function(k){return k.replace(/_/g," ")+": "+x[k];}).join(", ");
    return t("w_"+x)!==("w_"+x)?t("w_"+x):String(x).replace(/_/g," ");}).join(" · ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);
    p[fd.id]=fd.type==="select"?el.value:(fd.type==="checkbox"?el.checked:Number(el.value));});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/bundle",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1948-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`

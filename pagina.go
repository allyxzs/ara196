package main

const pagina = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 196 — Impressão 3D Básica</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(1000px 600px at 80% -10%,#2a1b4d,#100c1a 60%);color:#f0ebff;min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:28px 20px 48px}
nav{display:flex;gap:8px;flex-wrap:wrap}.pilula{border:1px solid #4c3a7a;background:rgba(255,255,255,.05);color:#d9d0ff;border-radius:999px;padding:7px 14px;font-size:13px}
.pilula.ativa{background:#8b5cf6;color:#fff;border-color:#8b5cf6}
h1{font-size:clamp(30px,5vw,50px);margin:18px 0 4px}h1 span{color:#c084fc}
.sub{color:#b3a8d9;max-width:640px;line-height:1.55}
.grade{display:grid;grid-template-columns:1.15fr .85fr;gap:18px;margin-top:24px}@media(max-width:820px){.grade{grid-template-columns:1fr}}
.cartao{background:rgba(255,255,255,.045);border:1px solid rgba(192,132,252,.25);border-radius:22px;padding:22px;backdrop-filter:blur(8px)}
/* impressora herói: pórtico + bocal + camadas empilhadas */
.impressora{position:relative;height:340px;border-radius:16px;background:linear-gradient(180deg,#1b1430,#120d22);overflow:hidden;border:1px solid #372a5e}
.portico{position:absolute;left:8%;right:8%;top:26px;height:14px;border-radius:7px;background:linear-gradient(90deg,#4c3a7a,#8b5cf6,#4c3a7a)}
.coluna{position:absolute;top:26px;width:14px;height:262px;background:#33265c;border-radius:7px}.coluna.e{left:8%}.coluna.d{right:8%}
.bocal{position:absolute;top:40px;left:50%;transform:translateX(-50%);width:0;height:0;border-left:16px solid transparent;border-right:16px solid transparent;border-top:26px solid #e9d5ff;filter:drop-shadow(0 0 12px #a855f7);transition:left .5s}
.mesa{position:absolute;left:5%;right:5%;bottom:44px;height:12px;border-radius:6px;background:#241a45;border:1px solid #4c3a7a}
.camadas{position:absolute;left:50%;transform:translateX(-50%);bottom:56px;width:190px;display:flex;flex-direction:column-reverse;gap:2px}
.camada{height:5px;border-radius:3px;background:linear-gradient(90deg,#7c3aed,#c084fc);box-shadow:0 0 8px rgba(168,85,247,.55)}
.legenda{position:absolute;bottom:12px;left:0;right:0;text-align:center;color:#a79fc7;font-size:13px}
.numeros{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin-top:16px}
.num{background:rgba(255,255,255,.05);border-radius:16px;padding:14px;text-align:center}
.num b{font-size:30px;display:block;color:#e9d5ff}.num span{color:#a79fc7;font-size:12px;text-transform:uppercase;letter-spacing:.06em}
label{display:block;font-size:13px;color:#b3a8d9;margin:14px 0 6px}
input[type=range]{width:100%;accent-color:#a855f7}
select,input[type=number]{width:100%;background:#1b1430;color:#f0ebff;border:1px solid #4c3a7a;border-radius:12px;padding:10px}
.linha{display:grid;grid-template-columns:1fr 1fr;gap:12px}
button{margin-top:18px;width:100%;background:linear-gradient(90deg,#7c3aed,#a855f7);color:#fff;border:0;border-radius:999px;padding:14px;font-size:16px;cursor:pointer}
.alerta{background:rgba(192,132,252,.12);border:1px solid rgba(192,132,252,.4);border-radius:14px;padding:12px 14px;margin-top:12px;font-size:14px;line-height:1.5}
.objetos{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:14px;margin-top:18px}
.objeto h3{margin:0 0 6px;font-size:16px}.objeto p{color:#b3a8d9;font-size:14px;line-height:1.5;margin:4px 0}
.tag{display:inline-block;background:rgba(168,85,247,.18);color:#e9d5ff;border-radius:999px;padding:3px 10px;font-size:12px}
footer{color:#8d81b8;font-size:13px;margin-top:28px;line-height:1.6}
</style></head><body><div class="wrap">
<nav><span class="pilula ativa">Fatiar</span><span class="pilula">Primeiros objetos</span><span class="pilula">Materiais</span><span class="pilula">127.0.0.1:1960 · local</span></nav>
<h1>Impressão 3D <span>Básica</span></h1>
<p class="sub">Modelagem, fatiamento e primeiros objetos — camada por camada, sem mistério. Ajuste o objeto e veja a pilha crescer: tempo, filamento e custo estimados na sua máquina.</p>
<div class="grade">
<section class="cartao">
<div class="impressora" aria-label="Impressora desenhada com as camadas do objeto empilhadas">
<div class="coluna e"></div><div class="coluna d"></div><div class="portico"></div><div class="bocal" id="bocal"></div>
<div class="camadas" id="camadas"></div><div class="mesa"></div>
<div class="legenda" id="legenda">suporte de celular · PLA</div></div>
<div class="numeros">
<div class="num"><b id="nCamadas">–</b><span>camadas</span></div>
<div class="num"><b id="nTempo">–</b><span>tempo</span></div>
<div class="num"><b id="nCusto">–</b><span>custo est.</span></div>
</div>
<div id="alertas"></div>
</section>
<section class="cartao">
<h2 style="margin-top:0">Fatiar um objeto</h2>
<div class="linha">
<div><label>Largura (mm)</label><input type="number" id="larg" value="80" min="5"></div>
<div><label>Altura (mm)</label><input type="number" id="alt" value="70" min="2"></div>
</div>
<label>Preenchimento: <b id="vInf">20%</b></label>
<input type="range" id="inf" min="0" max="100" value="20" step="5">
<label>Altura da camada: <b id="vCam">0,20 mm</b></label>
<input type="range" id="cam" min="8" max="32" value="20" step="2">
<label>Material</label>
<select id="mat"><option>PLA</option><option>PETG</option><option>ABS</option><option>TPU</option></select>
<button id="btn">Estimar impressão</button>
<p style="color:#a79fc7;font-size:13px;line-height:1.6">Modelo simplificado de caixa envolvente: o fatiador da sua impressora dá o número fino. Preços de referência fictícios.</p>
</section>
</div>
<h2 style="margin-top:30px">Primeiros objetos</h2>
<div class="objetos" id="objetos"></div>
<footer>ARA 196 · família 1xx Fundamentos &amp; Aprendizado · local e privado, zero dependências. Estimativa educacional — confira sempre a pré-visualização do fatiador e vigie a primeira camada.</footer>
</div>
<script>
const $=id=>document.getElementById(id);
function desenhaCamadas(n,alturaMM){
  const vis=Math.max(4,Math.min(30,Math.round(n/14)));
  const larg=Math.min(250,120+alturaMM);
  $('camadas').style.width=larg+'px';
  $('camadas').innerHTML=Array.from({length:vis},(_,i)=>'<div class="camada" style="width:'+(100-i*0.7)+'%"></div>').join('');
  $('bocal').style.left=(38+Math.random()*0+ (vis%5)*6)+'%';
}
async function estimar(){
  const corpo={objeto:'objeto da tela',largura_mm:+$('larg').value,profundidade_mm:90,altura_mm:+$('alt').value,parede_mm:1.6,preenchimento_pct:+$('inf').value,camada_mm:+$('cam').value/100,velocidade_mm_s:50,material:$('mat').value};
  const r=await fetch('/api/estimar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  const e=await r.json();
  if(e.erro){$('alertas').innerHTML='<div class="alerta">'+e.erro+'</div>';return;}
  $('nCamadas').textContent=e.camadas;
  $('nTempo').textContent=e.tempo_texto;
  $('nCusto').textContent='R$ '+e.custo_total_reais.toFixed(2).replace('.',',');
  $('legenda').textContent=e.material.nome+' · bico '+e.material.temp_bico_c+' °C · mesa '+e.material.temp_mesa_c+' °C · '+e.massa_g+' g · '+e.filamento_m+' m de filamento';
  $('alertas').innerHTML=e.alertas.map(a=>'<div class="alerta">'+a+'</div>').join('');
  desenhaCamadas(e.camadas,corpo.altura_mm);
}
$('inf').oninput=()=>{$('vInf').textContent=$('inf').value+'%';estimar();};
$('cam').oninput=()=>{$('vCam').textContent=($('cam').value/100).toFixed(2).replace('.',',')+' mm';estimar();};
$('btn').onclick=estimar;$('mat').onchange=estimar;
fetch('/api/demo').then(r=>r.json()).then(d=>{
  $('objetos').innerHTML=d.primeiros_objetos.map(o=>'<article class="cartao objeto"><span class="tag">'+o.nivel+' · ~'+o.tempo_ref_min+' min</span><h3>'+o.nome+'</h3><p>'+o.o_que_voce_aprende+'</p><p><b>Dica:</b> '+o.dica+'</p></article>').join('');
});
estimar();
</script></body></html>`

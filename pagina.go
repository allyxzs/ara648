package main

// Interface-objeto: quadro de cortiça com moldura de madeira, colunas
// riscadas a giz e cartões de tarefa de papel presos por percevejos
// coloridos, levemente tortos como num quadro de verdade.

func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 648 — Sincronizador de Tarefas</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3a2a1a;min-height:100vh;
background:#5d4630}
header{text-align:center;color:#f0dfbc;padding:20px 10px 2px}
h1{margin:0;font-size:30px}
.sub{color:#d8c49a;margin:4px 0 0;font-style:italic}
.quadro{max-width:1120px;margin:14px auto 36px;border:14px solid #7a5230;border-radius:10px;
background:radial-gradient(circle at 20% 30%,#d9b07c 0 6px,transparent 7px),
radial-gradient(circle at 70% 60%,#c89b6a 0 5px,transparent 6px),
radial-gradient(circle at 45% 85%,#e0ba88 0 6px,transparent 7px),
repeating-linear-gradient(35deg,#cfa873 0 22px,#c69f66 22px 44px);
background-size:90px 90px,110px 110px,130px 130px,auto;
box-shadow:0 18px 40px #000a,inset 0 0 60px #8a5f3655;padding:18px 20px 22px}
.placar{text-align:center;font-style:italic;color:#5d4020;font-size:17px;margin:0 0 14px}
.colunas{display:grid;grid-template-columns:repeat(3,1fr);gap:18px}
@media(max-width:820px){.colunas{grid-template-columns:1fr}}
.coluna h2{text-align:center;margin:0 0 12px;color:#fff8e6;font-size:19px;letter-spacing:2px;
text-transform:uppercase;text-shadow:1px 1px 0 #8a5f36;border-bottom:3px dashed #fff8e688;
padding-bottom:6px}
.cartao{position:relative;background:#fffbe8;border-radius:3px;padding:16px 14px 12px;
margin:0 4px 18px;box-shadow:3px 5px 10px #0006}
.cartao:nth-child(odd){transform:rotate(-1.3deg)}
.cartao:nth-child(even){transform:rotate(1.1deg)}
.cartao::before{content:"";position:absolute;top:-9px;left:50%;transform:translateX(-50%);
width:17px;height:17px;border-radius:50%;background:radial-gradient(circle at 35% 30%,#ff9d8a,#c0392b 65%);
box-shadow:0 3px 4px #0007}
.cartao b{font-size:17px}
.cartao .det{color:#6a5136;font-size:13px;margin-top:4px;line-height:1.5}
.prio{display:inline-block;border-radius:9px;padding:0 9px;font-size:12px;color:#fff}
.prio.urgente{background:#b5533c}.prio.alta{background:#d97b36}
.prio.media{background:#d9a441}.prio.baixa{background:#7a9a5b}
.fonte{display:inline-block;background:#7a5a34;color:#fff8e6;border-radius:9px;
padding:0 8px;font-size:11px;margin-right:3px}
.papel{background:#fffbe8;border-radius:3px;box-shadow:3px 5px 10px #0006;
padding:16px 20px;margin-top:20px;transform:rotate(-.3deg)}
.papel h2{margin-top:0;color:#5d4020}
.conflito{color:#8f3a26}
.plano{font-size:14px;line-height:1.55}
textarea{width:100%;min-height:140px;font-family:ui-monospace,monospace;font-size:12px;
background:#fffdf2;border:2px solid #c4ab77;border-radius:6px;padding:8px;color:#3a2a1a}
button{background:#7a5230;color:#fff8e6;border:2px solid #5d4020;border-radius:8px;
padding:8px 18px;font:inherit;cursor:pointer}
button:hover{background:#8a5f36}
.nota{font-size:13px;color:#7a5a34;font-style:italic}
</style></head><body>
<header><h1>📌 Sincronizador de Tarefas</h1>
<p class="sub">ARA 648 · tarefas espelhadas entre aplicativos, presas no quadro de cortiça — 127.0.0.1:6480</p></header>
<section class="quadro" aria-label="Quadro de cortiça com cartões de tarefa por coluna">
<p class="placar" id="placar">pendurando os cartões…</p>
<div class="colunas" id="colunas"></div>
<div class="papel">
<h2>⚠ Conflitos entre os apps</h2>
<div id="conflitos"></div>
<h2>Plano de espelho</h2>
<div class="plano" id="plano"></div>
<h2>Colar exportações de outros apps</h2>
<p class="nota">Cole seções <code>=== fonte: trello (json)</code> ou
<code>=== fonte: todoist (csv)</code> (esquemas: trello, todoist, github,
planilha, generico). Tudo é analisado nesta máquina; nenhum app é acessado
e nenhuma credencial é pedida — aplicar o plano é passo seu.</p>
<textarea id="entrada" aria-label="Exportações de tarefas em seções"></textarea>
<p><button id="espelhar">Prender no quadro</button></p>
<div id="erro" class="conflito"></div>
</div>
</section>
<script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const COLUNAS=[['a_fazer','A fazer'],['fazendo','Fazendo'],['feito','Feito'],['cancelado','Cancelado']];
function mostrar(d){
 document.getElementById('placar').textContent=d.entradas+' entradas de '+
  d.fontes.join(', ')+' → '+d.total+' tarefas ('+d.duplicadas_fundidas+' duplicadas fundidas)';
 document.getElementById('colunas').innerHTML=COLUNAS
  .filter(([s])=>d.tarefas.some(t=>t.status===s))
  .map(([s,rotulo])=>'<div class="coluna"><h2>'+rotulo+'</h2>'+
   d.tarefas.filter(t=>t.status===s).map(t=>
    '<article class="cartao"><b>'+esc(t.titulo)+'</b> '+
    '<span class="prio '+t.prioridade+'">'+t.prioridade+'</span>'+
    '<div class="det">prazo '+(t.prazo||'—')+
    (t.projeto?' · '+esc(t.projeto):'')+(t.responsavel?' · '+esc(t.responsavel):'')+
    '<br>'+t.fontes.map(f=>'<span class="fonte">'+esc(f)+'</span>').join('')+
    '</div></article>').join('')+'</div>').join('');
 document.getElementById('conflitos').innerHTML=d.conflitos.length?
  d.conflitos.map(c=>'<p class="conflito">⚠ '+esc(c)+'</p>').join(''):'<p>Nenhum conflito. 🎉</p>';
 document.getElementById('plano').innerHTML=d.plano.map(p=>'<div>· '+esc(p)+'</div>').join('');
}
fetch('/api/demo').then(r=>r.json()).then(mostrar);
document.getElementById('espelhar').onclick=async()=>{
 const r=await fetch('/api/espelhar',{method:'POST',
  body:document.getElementById('entrada').value});
 const d=await r.json();
 document.getElementById('erro').textContent=d.erro?'⚠ '+d.erro:'';
 if(!d.erro) mostrar(d);
};
</script></body></html>
`
}

package main

const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Salão de Xadrez — Go</title>
<style>
  :root{
    --bg:#141a14; --panel:#1d261d; --panel-2:#243024; --line:#36452f;
    --buff:#e8d9b0; --feltgreen:#5d7c5a; --brass:#c9a227;
    --ink:#efe9d8; --ink-dim:#a8b09a; --hl:#e7c95e;
  }
  *{box-sizing:border-box;margin:0;padding:0}
  body{
    background:radial-gradient(1200px 600px at 50% -10%, #1d2a1d 0%, var(--bg) 60%);
    color:var(--ink); font-family:Georgia,'Times New Roman',serif;
    min-height:100vh; display:flex; flex-direction:column; align-items:center;
    padding:18px 14px 40px;
  }
  header{text-align:center;margin-bottom:14px}
  header h1{font-size:clamp(26px,5vw,38px);letter-spacing:.06em;font-weight:600}
  header h1 .pawn{color:var(--brass)}
  header p{color:var(--ink-dim);font-size:13px;font-style:italic;margin-top:2px}
  .layout{display:flex;gap:22px;flex-wrap:wrap;justify-content:center;width:100%;max-width:980px}
  .board-col{display:flex;flex-direction:column;align-items:center;gap:10px}
  .board-frame{
    padding:14px;background:linear-gradient(160deg,#3a2c1d,#2a1f14);
    border:1px solid #4d3a25;border-radius:8px;
    box-shadow:0 14px 34px rgba(0,0,0,.5), inset 0 1px 0 rgba(255,255,255,.06);
  }
  .board-wrap{position:relative}
  #board{
    display:grid;grid-template-columns:repeat(8,1fr);
    width:min(92vw,460px);aspect-ratio:1/1;
    border:2px solid #1a140c;user-select:none;touch-action:manipulation;
  }
  .sq{position:relative;display:flex;align-items:center;justify-content:center;
    font-size:clamp(26px,8.2vw,44px);cursor:pointer;line-height:1}
  .sq.light{background:var(--buff)} .sq.dark{background:var(--feltgreen)}
  .sq .coord{position:absolute;font-size:10px;font-weight:700;pointer-events:none}
  .sq .coord.file{right:3px;bottom:2px} .sq .coord.rank{left:3px;top:2px}
  .sq.light .coord{color:#7d6f47} .sq.dark .coord{color:#dfe8d6}
  .sq.lastmove::after{content:"";position:absolute;inset:0;background:rgba(231,201,94,.34);pointer-events:none}
  .sq.selected::after{content:"";position:absolute;inset:0;background:rgba(201,162,39,.45);pointer-events:none}
  .sq.incheck::after{content:"";position:absolute;inset:0;
    background:radial-gradient(circle, rgba(194,91,74,.75) 0%, rgba(194,91,74,0) 70%);pointer-events:none}
  .sq .dot{position:absolute;width:26%;height:26%;border-radius:50%;
    background:rgba(20,26,20,.32);pointer-events:none}
  .sq .ring{position:absolute;inset:6%;border-radius:50%;
    border:3px solid rgba(20,26,20,.35);pointer-events:none}
  .piece{pointer-events:none}
  .piece.w{color:#f7f1df;text-shadow:0 0 2px #5a4a23,0 1px 1px #3b3014,1px 0 1px #3b3014,-1px 0 1px #3b3014}
  .piece.b{color:#23211c;text-shadow:0 0 2px rgba(247,241,223,.55)}
  .bar{width:min(92vw,460px);display:flex;align-items:center;justify-content:space-between;
    gap:8px;font-size:14px;color:var(--ink-dim);min-height:24px}
  .bar .captured{font-size:18px;letter-spacing:1px;min-height:22px}
  #status{width:min(92vw,460px);text-align:center;font-size:15px;padding:8px 10px;
    background:var(--panel);border:1px solid var(--line);border-radius:6px}
  #status.thinking{color:var(--hl);font-style:italic}
  #status.gameover{color:var(--brass);font-weight:700;letter-spacing:.04em}
  .side{width:min(92vw,360px);display:flex;flex-direction:column;gap:14px}
  .card{background:var(--panel);border:1px solid var(--line);border-radius:8px;padding:14px}
  .card h2{font-size:12px;text-transform:uppercase;letter-spacing:.18em;
    color:var(--brass);font-weight:700;margin-bottom:10px}
  .ladder{display:flex;flex-direction:column-reverse;gap:4px}
  .rung{display:flex;align-items:center;gap:10px;padding:6px 8px;border-radius:5px;
    cursor:pointer;border:1px solid transparent;transition:background .15s,border-color .15s}
  .rung:hover{background:var(--panel-2)}
  .rung.active{background:var(--panel-2);border-color:var(--brass)}
  .rung .lvl{width:26px;height:26px;border-radius:50%;display:flex;align-items:center;
    justify-content:center;background:#161e16;border:1px solid var(--line);
    font-size:13px;font-weight:700;flex-shrink:0}
  .rung.active .lvl{background:var(--brass);color:#1c1608;border-color:var(--brass)}
  .rung .nm{font-size:14px;flex:1} .rung .elo{font-size:12px;color:var(--ink-dim)}
  .controls{display:flex;flex-wrap:wrap;gap:8px}
  button.ctl{flex:1;min-width:96px;background:var(--panel-2);color:var(--ink);
    border:1px solid var(--line);border-radius:5px;padding:9px 10px;font-size:14px;
    cursor:pointer;font-family:inherit;transition:border-color .15s,background .15s}
  button.ctl:hover{border-color:var(--brass)}
  button.ctl.primary{background:var(--brass);color:#1c1608;border-color:var(--brass);font-weight:700}
  .colorpick{display:flex;gap:8px;margin-top:8px}
  .colorpick button{flex:1}
  .colorpick button.on{border-color:var(--brass);background:#2e3a26}
  #moves{max-height:220px;overflow-y:auto;font-size:14px;
    display:grid;grid-template-columns:34px 1fr 1fr;gap:2px 6px}
  #moves .num{color:var(--ink-dim)}
  #moves .mv{padding:1px 4px;border-radius:3px}
  #moves .mv.last{background:var(--panel-2);color:var(--hl)}
  #moves:empty::before{content:"A partida ainda não começou.";color:var(--ink-dim);
    font-style:italic;grid-column:1/-1}
  #promo{position:absolute;inset:0;display:none;align-items:center;justify-content:center;
    background:rgba(10,14,10,.72);z-index:5}
  #promo .box{background:var(--panel);border:1px solid var(--brass);border-radius:8px;
    padding:14px;display:flex;gap:10px}
  #promo button{font-size:40px;width:64px;height:64px;cursor:pointer;
    background:var(--buff);border:1px solid var(--line);border-radius:6px}
  @media (max-width:820px){ .side{width:min(92vw,460px)} }
</style>
</head>
<body>
<header>
  <h1><span class="pawn">♟</span> Salão de Xadrez</h1>
  <p>Motor escrito em Go · interface no navegador</p>
</header>
<div class="layout">
  <div class="board-col">
    <div class="bar"><span id="oppName">—</span><span class="captured" id="capByAI"></span></div>
    <div class="board-frame"><div class="board-wrap">
      <div id="board"></div>
      <div id="promo"><div class="box" id="promoBox"></div></div>
    </div></div>
    <div class="bar"><span>Você</span><span class="captured" id="capByMe"></span></div>
    <div id="status">Carregando…</div>
  </div>
  <div class="side">
    <div class="card"><h2>Escada de níveis</h2><div class="ladder" id="ladder"></div></div>
    <div class="card"><h2>Partida</h2>
      <div class="controls">
        <button class="ctl primary" id="btnNew">Nova partida</button>
        <button class="ctl" id="btnUndo">Voltar lance</button>
      </div>
      <div class="colorpick">
        <button class="ctl on" id="pickW">Jogar de Brancas</button>
        <button class="ctl" id="pickB">Jogar de Pretas</button>
      </div>
    </div>
    <div class="card"><h2>Lances</h2><div id="moves"></div></div>
  </div>
</div>
<script>
const GLYPH={k:"♚",q:"♛",r:"♜",b:"♝",n:"♞",p:"♟"};
const NIVEIS=[["Curioso","~400"],["Iniciante","~600"],["Casual","~800"],["De clube","~1000"],
  ["Competidor","~1200"],["Estrategista","~1400"],["Candidato","~1600"],
  ["Especialista","~1800"],["Mestre","~2000"],["Grão-Mestre","2200+"]];
let st=null, selected=-1, level=0, color="w", busy=false;
const boardEl=document.getElementById("board"), statusEl=document.getElementById("status");

async function api(path){
  const r=await fetch(path); st=await r.json(); level=st.level; render();
}
function isMine(p){ return p!=="." && ((st.player==="w")===(p===p.toUpperCase())); }

function render(){
  boardEl.innerHTML="";
  const flip = st.player==="b";
  for(let vis=0;vis<64;vis++){
    const i=flip?63-vis:vis, r=i>>3, c=i&7;
    const sq=document.createElement("div");
    sq.className="sq "+(((r+c)&1)===0?"light":"dark");
    if(i===st.lastFrom||i===st.lastTo) sq.classList.add("lastmove");
    if(i===selected) sq.classList.add("selected");
    if(i===st.checkSq) sq.classList.add("incheck");
    const p=st.board[i];
    if(p!=="."){
      const sp=document.createElement("span");
      sp.className="piece "+(p===p.toUpperCase()?"w":"b");
      sp.textContent=GLYPH[p.toLowerCase()];
      sq.appendChild(sp);
    }
    if(selected>=0){
      const pref=sqName(selected)+sqName(i);
      if(st.legal.some(m=>m.startsWith(pref))){
        const mark=document.createElement("div");
        mark.className=(p!==".")?"ring":"dot";
        sq.appendChild(mark);
      }
    }
    const visR=vis>>3, visC=vis&7;
    if(visR===7){const f=document.createElement("span");f.className="coord file";
      f.textContent="abcdefgh"[c];sq.appendChild(f);}
    if(visC===0){const rk=document.createElement("span");rk.className="coord rank";
      rk.textContent=8-r;sq.appendChild(rk);}
    sq.onclick=()=>onSquare(i);
    boardEl.appendChild(sq);
  }
  document.getElementById("capByMe").textContent=st.capMe;
  document.getElementById("capByAI").textContent=st.capAI;
  statusEl.textContent=st.status;
  statusEl.className=st.over?"gameover":"";
  document.getElementById("oppName").textContent=
    "Nível "+(level+1)+" — "+NIVEIS[level][0]+" ("+NIVEIS[level][1]+")";
  document.querySelectorAll(".rung").forEach((r,j)=>r.classList.toggle("active",j===level));
  const mv=document.getElementById("moves"); mv.innerHTML="";
  for(let i=0;i<st.history.length;i+=2){
    const n=document.createElement("span");n.className="num";n.textContent=(i/2+1)+".";
    mv.appendChild(n);
    for(let j=0;j<2;j++){
      const cell=document.createElement("span");
      cell.className="mv"+(i+j===st.history.length-1?" last":"");
      cell.textContent=st.history[i+j]||"";
      mv.appendChild(cell);
    }
  }
  mv.scrollTop=mv.scrollHeight;
}
function sqName(i){ return "abcdefgh"[i&7]+(8-(i>>3)); }

async function onSquare(i){
  if(busy||!st||st.over||st.turn!==st.player) return;
  if(selected>=0){
    const pref=sqName(selected)+sqName(i);
    const cands=st.legal.filter(m=>m.startsWith(pref));
    if(cands.length===1){ await play(cands[0]); return; }
    if(cands.length>1){ askPromotion(pref); return; }
  }
  const p=st.board[i];
  selected = (p!=="."&&isMine(p)) ? i : -1;
  render();
}
async function play(m){
  busy=true; selected=-1;
  statusEl.textContent=NIVEIS[level][0]+" está pensando…";
  statusEl.className="thinking";
  await api("/api/move?m="+m);
  busy=false;
}
function askPromotion(pref){
  const box=document.getElementById("promoBox"); box.innerHTML="";
  for(const pr of ["q","r","b","n"]){
    const b=document.createElement("button");
    b.textContent=GLYPH[pr];
    b.onclick=async()=>{
      document.getElementById("promo").style.display="none";
      await play(pref+pr);
    };
    box.appendChild(b);
  }
  document.getElementById("promo").style.display="flex";
}

const ladder=document.getElementById("ladder");
NIVEIS.forEach((L,i)=>{
  const d=document.createElement("div");
  d.className="rung";
  d.innerHTML='<span class="lvl">'+(i+1)+'</span><span class="nm">'+L[0]+
    '</span><span class="elo">'+L[1]+'</span>';
  d.onclick=()=>{ level=i; api("/api/new?level="+i+"&color="+color); };
  ladder.appendChild(d);
});
document.getElementById("btnNew").onclick=()=>api("/api/new?level="+level+"&color="+color);
document.getElementById("btnUndo").onclick=()=>api("/api/undo");
document.getElementById("pickW").onclick=()=>{
  color="w";
  document.getElementById("pickW").classList.add("on");
  document.getElementById("pickB").classList.remove("on");
  api("/api/new?level="+level+"&color=w");
};
document.getElementById("pickB").onclick=()=>{
  color="b";
  document.getElementById("pickB").classList.add("on");
  document.getElementById("pickW").classList.remove("on");
  api("/api/new?level="+level+"&color=b");
};
api("/api/state");
</script>
</body>
</html>`

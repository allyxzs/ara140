// pagina.go — UI do ARA 140: preto espacial de vidro, neon
// roxo/azul, órbitas desenhadas como herói. Compare planetas
// clicando neles e arraste o slider de distância para sentir a
// escala do Sistema Solar (logarítmica, como deve ser).

package main

func paginaHTML() string {
	return `<!doctype html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 140 · Astronomia Básica</title>
<style>
  :root{--roxo:#a78bfa;--azul:#60a5fa;--texto:#f5f3ff;--muted:#a5b4fc;--vidro:rgba(139,92,246,.09);--borda:rgba(167,139,250,.26)}
  *{box-sizing:border-box} body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--texto);
    background:radial-gradient(900px 540px at 88% -10%,rgba(124,58,237,.42),transparent 60%),
               radial-gradient(760px 540px at -10% 112%,rgba(37,99,235,.28),transparent 60%),
               linear-gradient(160deg,#050510,#0d0a26 55%,#030308);min-height:100vh}
  .wrap{max-width:1120px;margin:0 auto;padding:28px 20px 48px}
  header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
  .marca{display:flex;gap:14px;align-items:center}
  .logo{width:54px;height:54px;border-radius:50%;background:radial-gradient(circle at 34% 30%,#c4b5fd,#6d28d9 62%,#2e1065);
    display:grid;place-items:center;font-weight:800;font-size:19px;box-shadow:0 0 30px rgba(139,92,246,.6)}
  h1{margin:0;font-size:28px;letter-spacing:-.02em}.sub{color:var(--muted);margin-top:2px}
  nav{display:flex;gap:8px;flex-wrap:wrap}
  .pilula{border:1px solid var(--borda);background:var(--vidro);color:var(--texto);padding:8px 16px;
    border-radius:999px;cursor:pointer;font-size:14px;backdrop-filter:blur(8px)}
  .pilula.ativa{background:linear-gradient(90deg,#7c3aed,#60a5fa);color:#0b0620;font-weight:700;border-color:transparent}
  .heroi{margin-top:22px;border:1px solid var(--borda);border-radius:28px;padding:10px 22px 18px;
    background:linear-gradient(150deg,rgba(139,92,246,.13),rgba(3,3,8,.6));backdrop-filter:blur(14px);
    box-shadow:0 24px 60px rgba(0,0,0,.5)}
  .heroi h2{margin:12px 0 2px;font-size:21px}.heroi p{margin:0;color:var(--muted)}
  svg{width:100%;height:auto;display:block}
  .planeta{cursor:pointer}.planeta:hover{filter:brightness(1.3)}
  .planeta.selecionado{filter:drop-shadow(0 0 9px rgba(196,181,253,.95)) brightness(1.25)}
  .grade{display:grid;grid-template-columns:.92fr 1.08fr;gap:18px;margin-top:18px}
  @media(max-width:860px){.grade{grid-template-columns:1fr}}
  .cartao{border:1px solid var(--borda);border-radius:22px;padding:20px;background:var(--vidro);backdrop-filter:blur(12px)}
  .cartao h3{margin:0 0 6px;font-size:16px;color:#ddd6fe;text-transform:uppercase;letter-spacing:.08em}
  .cartao p{color:var(--muted);line-height:1.55}
  .nome-planeta{font-size:40px;font-weight:800;letter-spacing:-.02em;margin:4px 0 0}
  .fato{color:#e9d5ff;line-height:1.6}
  .numeros{display:grid;grid-template-columns:1fr 1fr;gap:12px;margin-top:16px}
  .num{border:1px solid var(--borda);border-radius:18px;padding:14px;background:rgba(3,3,8,.5)}
  .num .v{font-size:28px;font-weight:800;letter-spacing:-.03em}
  .num .v span{font-size:14px;color:var(--roxo)}
  .num .r{color:var(--muted);font-size:13px;margin-top:2px}
  label{display:flex;justify-content:space-between;color:var(--muted);font-size:14px;margin:16px 0 6px}
  label b{color:var(--texto);font-size:16px}
  input[type=range]{width:100%;accent-color:var(--roxo);height:28px}
  .leitura{font-size:17px;line-height:1.6;color:#ede9fe;margin-top:14px}
  .mini{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:14px;margin-top:18px}
  .mini .grande{font-size:24px;font-weight:800}
  .mini p{color:var(--muted);line-height:1.55;margin:6px 0 0}
  .nota{color:var(--muted);font-size:13px;line-height:1.55;margin-top:16px}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="marca"><div class="logo">140</div>
      <div><h1>Astronomia Básica</h1><div class="sub">céu, planetas e escalas do universo · local e privado</div></div>
    </div>
    <nav id="nav-planetas"></nav>
  </header>

  <section class="heroi">
    <h2>O Sistema Solar, do alto</h2>
    <p>Órbitas em escala logarítmica de distância — em escala real, os planetas internos
    sumiriam colados no Sol. Clique num planeta para comparar com a Terra.</p>
    <svg id="orbitas" viewBox="0 0 1040 520" role="img" aria-label="Órbitas dos planetas"></svg>
  </section>

  <div class="grade">
    <section class="cartao">
      <h3>Planeta em foco</h3>
      <div class="nome-planeta" id="p-nome">Marte</div>
      <p class="fato" id="p-fato"></p>
      <div class="numeros">
        <div class="num"><div class="v" id="p-distancia">–</div><div class="r">distância média do Sol</div></div>
        <div class="num"><div class="v" id="p-ano">–</div><div class="r">duração do ano</div></div>
        <div class="num"><div class="v" id="p-dia">–</div><div class="r">duração do dia</div></div>
        <div class="num"><div class="v" id="p-luas">–</div><div class="r">luas conhecidas</div></div>
        <div class="num"><div class="v" id="p-temp">–</div><div class="r">temperatura média</div></div>
        <div class="num"><div class="v" id="p-luz">–</div><div class="r">tempo da luz do Sol até lá</div></div>
      </div>
    </section>
    <section class="cartao">
      <h3>Você, nesse planeta</h3>
      <p>Arraste sua massa e sua idade: o peso muda com a gravidade, e o aniversário
      muda com o tamanho do ano local.</p>
      <label>Sua massa na Terra <b><span id="massa-valor">70</span> kg</b></label>
      <input id="massa" type="range" min="20" max="150" step="1" value="70">
      <label>Sua idade <b><span id="idade-valor">30</span> anos</b></label>
      <input id="idade" type="range" min="1" max="100" step="1" value="30">
      <div class="numeros">
        <div class="num"><div class="v" id="v-peso">–</div><div class="r">peso que você sentiria</div></div>
        <div class="num"><div class="v" id="v-idade">–</div><div class="r">sua idade em anos locais</div></div>
      </div>
      <p class="leitura" id="leitura"></p>
      <h3 style="margin-top:22px">E a escala das distâncias?</h3>
      <label>Se o Sol fosse uma bola de <b><span id="bola-valor">23</span> cm</b></label>
      <input id="bola" type="range" min="5" max="100" step="1" value="23">
      <p class="leitura" id="escala-leitura"></p>
    </section>
  </div>

  <div class="mini">
    <section class="cartao"><div class="grande">8 minutos</div>
      <p>É o tempo que a luz do Sol leva para chegar à Terra. Se o Sol apagasse agora,
      só saberíamos 8 minutos depois.</p></section>
    <section class="cartao"><div class="grande">4,24 anos-luz</div>
      <p>Proxima Centauri, a estrela mais próxima: olhar para ela é ver 4,24 anos no passado.</p></section>
    <section class="cartao"><div class="grande">1 UA</div>
      <p>A unidade astronômica é a distância média Terra–Sol: cerca de 150 milhões de km,
      a régua do Sistema Solar.</p></section>
    <section class="cartao"><div class="grande">Lua a 1,3 s-luz</div>
      <p>A Lua está a 384 mil km: a luz leva 1,3 segundo. Nas conversas com a Apollo,
      cada resposta demorava quase 3 segundos.</p></section>
  </div>
  <p class="nota">ARA 140 roda só na sua máquina (127.0.0.1:1400), sem rede externa e sem telemetria.
  Distâncias e períodos são valores médios; o desenho das órbitas usa escala logarítmica para
  caber na tela — o modelo em escala ao lado mostra as proporções reais.</p>
</div>
<script>
const PLANETAS = [
  {nome:"Mercúrio",cor:"#b8a89a",ua:0.387,raio:2439.7,g:3.70,dia:1407.6,ano:88.0,luas:0,temp:167,fato:"Um dia solar em Mercúrio dura 176 dias terrestres: dois anos mercurianos."},
  {nome:"Vênus",cor:"#e8c07d",ua:0.723,raio:6051.8,g:8.87,dia:-2802.0,ano:224.7,luas:0,temp:464,fato:"Vênus gira ao contrário e tão devagar que o dia é mais longo que o ano."},
  {nome:"Terra",cor:"#4f9cf9",ua:1.000,raio:6371.0,g:9.81,dia:24.0,ano:365.25,luas:1,temp:15,fato:"O único planeta conhecido com vida — e com oceanos líquidos na superfície."},
  {nome:"Marte",cor:"#e07a4f",ua:1.524,raio:3389.5,g:3.71,dia:24.7,ano:687.0,luas:2,temp:-65,fato:"O Monte Olimpo, em Marte, tem quase o triplo da altura do Everest."},
  {nome:"Júpiter",cor:"#d9b48c",ua:5.203,raio:69911.0,g:24.79,dia:9.9,ano:4331.0,luas:95,temp:-110,fato:"Cabem mais de 1.300 Terras dentro de Júpiter; a Grande Mancha é uma tempestade maior que a Terra."},
  {nome:"Saturno",cor:"#e3cf9e",ua:9.537,raio:58232.0,g:10.44,dia:10.7,ano:10747.0,luas:146,temp:-140,fato:"Saturno é tão leve que flutuaria numa banheira gigante: densidade menor que a da água."},
  {nome:"Urano",cor:"#8fd8dd",ua:19.19,raio:25362.0,g:8.87,dia:-17.2,ano:30589.0,luas:28,temp:-195,fato:"Urano gira deitado, com o eixo inclinado a 98°: rola pela órbita como uma bola."},
  {nome:"Netuno",cor:"#5f7df9",ua:30.07,raio:24622.0,g:11.15,dia:16.1,ano:59800.0,luas:16,temp:-200,fato:"Os ventos de Netuno passam de 2.000 km/h, os mais rápidos do Sistema Solar."}
];
const $ = (id) => document.getElementById(id);
const fmt = (v,c=1) => v.toLocaleString("pt-BR",{minimumFractionDigits:c,maximumFractionDigits:c});
let atual = PLANETAS[3];

function desenharOrbitas(){
  const cx=520, cy=262;
  const raioVisual = (ua) => 38 + 212*Math.log10(1+ua)/Math.log10(31.07);
  let s = "";
  for(let i=0;i<110;i++){
    const x=(i*197+53)%1040, y=(i*113+29)%520;
    s += '<circle cx="'+x+'" cy="'+y+'" r="'+(1+i%2)+'" fill="#c4b5fd" opacity="0.5"/>';
  }
  const angulos=[-38,24,-72,48,-18,66,-54,12];
  PLANETAS.forEach((p,i)=>{
    const r=raioVisual(p.ua);
    s += '<circle cx="'+cx+'" cy="'+cy+'" r="'+r.toFixed(1)+'" fill="none" stroke="rgba(165,180,252,.32)" stroke-width="1.4"/>';
    const rad=angulos[i]*Math.PI/180;
    const px=cx+r*Math.cos(rad), py=cy+r*Math.sin(rad)*0.92;
    const tam=5+11*Math.log10(1+p.raio/6371);
    if(p.nome==="Saturno"){
      s += '<ellipse cx="'+px+'" cy="'+py+'" rx="'+(tam*2.1)+'" ry="'+(tam*0.62)+'" fill="none" stroke="#e3cf9e" stroke-width="3" opacity="0.8"/>';
    }
    s += '<circle class="planeta'+(p===atual?" selecionado":"")+'" data-nome="'+p.nome+'" cx="'+px.toFixed(1)+'" cy="'+py.toFixed(1)+'" r="'+tam.toFixed(1)+'" fill="'+p.cor+'" stroke="#e0e7ff" stroke-width="1.6"><title>'+p.nome+'</title></circle>';
    s += '<text x="'+px.toFixed(1)+'" y="'+(py-tam-8).toFixed(1)+'" fill="#ede9fe" font-size="14" font-weight="700" text-anchor="middle">'+p.nome+'</text>';
  });
  s += '<circle cx="'+cx+'" cy="'+cy+'" r="21" fill="#fbbf24" stroke="#fde68a" stroke-width="5" style="filter:drop-shadow(0 0 18px rgba(251,191,36,.8))"/>';
  $("orbitas").innerHTML = s;
  document.querySelectorAll(".planeta").forEach(el=>
    el.addEventListener("click", ()=> selecionar(el.dataset.nome)));
}
function selecionar(nome){
  atual = PLANETAS.find(p=>p.nome===nome) || atual;
  document.querySelectorAll("#nav-planetas .pilula").forEach(b=>
    b.classList.toggle("ativa", b.dataset.nome===atual.nome));
  desenharOrbitas();
  atualizar();
}
function atualizar(){
  const p = atual;
  $("p-nome").textContent = p.nome;
  $("p-fato").textContent = p.fato;
  $("p-distancia").innerHTML = fmt(p.ua,2) + " <span>UA</span>";
  $("p-ano").innerHTML = fmt(p.ano,0) + " <span>dias</span>";
  $("p-dia").innerHTML = fmt(Math.abs(p.dia),1) + " <span>h"+(p.dia<0?" (retrógrado)":"")+"</span>";
  $("p-luas").textContent = p.luas;
  $("p-temp").innerHTML = fmt(p.temp,0) + " <span>°C</span>";
  const luzMin = p.ua*149597870.7/299792.458/60;
  $("p-luz").innerHTML = luzMin>=90 ? fmt(luzMin/60,1)+" <span>h</span>" : fmt(luzMin,1)+" <span>min</span>";
  const massa=+$("massa").value, idade=+$("idade").value;
  $("massa-valor").textContent=massa; $("idade-valor").textContent=idade;
  const pesoKg = massa*p.g/9.80665;
  const idadeLocal = idade*365.25/p.ano;
  $("v-peso").innerHTML = fmt(pesoKg,1)+" <span>kg</span>";
  $("v-idade").innerHTML = fmt(idadeLocal,2)+" <span>anos</span>";
  $("leitura").textContent = "Em "+p.nome+", quem tem "+massa+" kg na Terra sente o peso de "+
    fmt(pesoKg,1)+" kg; "+idade+" anos terrestres viram "+fmt(idadeLocal,2)+" anos locais.";
  const bola=+$("bola").value;
  $("bola-valor").textContent=bola;
  const fator=(bola/100)/(2*695700); // m do modelo por km real
  const terraM=149597870.7*fator, terraMm=2*6371*fator*1000, netunoM=30.07*149597870.7*fator;
  $("escala-leitura").textContent = "Com o Sol do tamanho de uma bola de "+bola+" cm, a Terra seria uma bolinha de "+
    fmt(terraMm,1)+" mm a "+fmt(terraM,1)+" m de distância — e Netuno ficaria a "+fmt(netunoM,0)+" m, quase um quarteirão.";
}
const nav = $("nav-planetas");
PLANETAS.forEach(p=>{
  const b=document.createElement("button");
  b.className="pilula"; b.textContent=p.nome; b.dataset.nome=p.nome;
  b.addEventListener("click", ()=> selecionar(p.nome));
  nav.appendChild(b);
});
["massa","idade","bola"].forEach(id=>$(id).addEventListener("input",atualizar));
selecionar("Marte");
</script>
</body>
</html>
`
}

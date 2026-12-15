package main

import (
	"fmt"
	"strings"
)

// paginaHTML monta o pregão antigo: quadro de cotações em verde-lousa com
// moldura de latão, fita ticker de papel correndo e a boleta de papel para
// analisar a série do usuário. Sem CDN, sem fonte externa.
func paginaHTML() string {
	a := analiseDemo()
	pontos := pontosDemo()
	simples := RetornosSimples(pontos)

	// fita ticker: últimos 14 pregões da série fictícia, duplicados p/ o loop
	var fita strings.Builder
	for volta := 0; volta < 2; volta++ {
		for i := len(pontos) - 14; i < len(pontos); i++ {
			seta := "▲"
			if simples[i-1] < 0 {
				seta = "▼"
			}
			fmt.Fprintf(&fita, `<span class="tick">FICT %s&nbsp; <b>%s</b> %s %s</span>`,
				pontos[i].Data[5:], numero(pontos[i].Fechamento), seta, percentual(simples[i-1]))
		}
	}

	// linha da série para o quadro (viewBox 0 0 430 160)
	var linha strings.Builder
	for i, p := range pontos {
		x := 8 + 414*float64(i)/float64(len(pontos)-1)
		y := 148 - 132*(p.Fechamento-a.Minimo)/(a.Maximo-a.Minimo)
		fmt.Fprintf(&linha, "%.1f,%.1f ", x, y)
	}
	mc := MediasMoveis(pontos, a.JanelaCurta)
	ml := MediasMoveis(pontos, a.JanelaLonga)
	linhaMedia := func(valores []float64) string {
		var sb strings.Builder
		for i, v := range valores {
			if v != v { // NaN: janela ainda não encheu
				continue
			}
			x := 8 + 414*float64(i)/float64(len(pontos)-1)
			y := 148 - 132*(v-a.Minimo)/(a.Maximo-a.Minimo)
			fmt.Fprintf(&sb, "%.1f,%.1f ", x, y)
		}
		return sb.String()
	}

	var cruzamentos strings.Builder
	for _, c := range a.Cruzamentos {
		fmt.Fprintf(&cruzamentos, "<li>%s — cruzamento de <b>%s</b> (curta %s · longa %s)</li>",
			c.Data, c.Tipo, numero(c.MediaCurta), numero(c.MediaLonga))
	}

	var ultimos strings.Builder
	for i := len(pontos) - 6; i < len(pontos); i++ {
		fmt.Fprintf(&ultimos, "<tr><td>%s</td><td class=\"num\">%s</td><td class=\"num\">%s</td></tr>",
			pontos[i].Data, numero(pontos[i].Fechamento), percentual(simples[i-1]))
	}

	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 920 — Economia &amp; Mercados · pregão antigo</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#f2e7c9;
    background:
      repeating-linear-gradient(90deg, #3a2817 0 90px, #33220f 90px 180px),
      #33220f; padding: 22px 14px 44px; }
  .pregao { max-width: 1020px; margin: 0 auto; }
  .letreiro { text-align:center; margin-bottom: 10px; }
  .letreiro .placa { display:inline-block; background: linear-gradient(#c9a24d,#a37f33);
    color:#2b1d08; padding: 10px 34px; border: 3px double #5c4515; border-radius: 6px;
    box-shadow: 0 4px 14px rgba(0,0,0,.55); }
  .letreiro h1 { margin:0; font-size: 30px; letter-spacing: 4px; }
  .letreiro p { margin:2px 0 0; font-style: italic; font-size: 14px; }
  .fita { background:#f6eed3; color:#3d2c10; transform: rotate(-.6deg);
    border-top: 2px dashed #b8a678; border-bottom: 2px dashed #b8a678;
    overflow:hidden; white-space:nowrap; margin: 16px -6px; padding: 7px 0;
    box-shadow: 0 3px 10px rgba(0,0,0,.5); font-family: "Courier New", monospace; font-size:14px; }
  .fita .corre { display:inline-block; animation: corre 38s linear infinite; }
  .fita:hover .corre { animation-play-state: paused; }
  @keyframes corre { from { transform: translateX(0); } to { transform: translateX(-50%); } }
  .tick { margin: 0 18px; }
  .quadro { background: radial-gradient(ellipse at 50% 30%, #2f5240, #213d2e 75%);
    border: 10px solid #6e5220; outline: 3px solid #c9a24d; border-radius: 4px;
    padding: 20px 26px 16px; box-shadow: inset 0 0 60px rgba(0,0,0,.45), 0 8px 24px rgba(0,0,0,.6); }
  .quadro h2 { margin:0 0 4px; text-align:center; letter-spacing:3px; font-size:19px; color:#e8d9a8; }
  .quadro .sub { text-align:center; font-style:italic; margin:0 0 14px; color:#cfe0cf; font-size:14px; }
  .colunas { display:grid; grid-template-columns: 1fr 1fr; gap: 26px; }
  @media (max-width: 760px) { .colunas { grid-template-columns: 1fr; } }
  table { width:100%; border-collapse: collapse; font-size:15px; }
  td, th { padding: 5px 6px; border-bottom: 1px dotted rgba(232,217,168,.4); text-align:left; }
  td.num, th.num { text-align:right; font-family:"Courier New", monospace; }
  .destaque { color:#ffd97a; font-weight:bold; }
  ul.cruz { margin:8px 0 0; padding-left:20px; font-size:14.5px; line-height:1.55; }
  .legenda { font-size:13px; font-style:italic; color:#cfe0cf; margin-top:6px; }
  .boleta { background:#f6eed3; color:#3d2c10; margin-top:22px; padding:20px 24px;
    border-radius:3px; box-shadow:0 6px 18px rgba(0,0,0,.55); position:relative; }
  .boleta::before { content:""; position:absolute; top:0; left:0; right:0; height:10px;
    background: radial-gradient(circle at 10px 0, transparent 7px, #f6eed3 7.5px); background-size:22px 10px; }
  .boleta h2 { margin:4px 0 2px; letter-spacing:2px; font-size:18px; text-align:center; }
  .boleta p { text-align:center; font-style:italic; margin:0 0 12px; font-size:14px; }
  .boleta textarea { width:100%; height:110px; font-family:"Courier New",monospace; font-size:13px;
    background:#fffdf4; border:1px solid #b8a678; padding:8px; }
  .campos { display:flex; gap:14px; flex-wrap:wrap; align-items:end; margin-top:10px; }
  .campos label { font-size:13px; display:flex; flex-direction:column; gap:4px; }
  .campos input[type=number] { width:90px; padding:6px; font-family:inherit; border:1px solid #b8a678; background:#fffdf4; }
  button { background:#2e4634; color:#f2e7c9; border:2px solid #c9a24d; padding:10px 22px;
    font-family:inherit; font-size:15px; letter-spacing:1px; cursor:pointer; border-radius:3px; }
  button:hover { background:#3a5a43; }
  #resultado { margin-top:16px; }
  #resultado:empty { display:none; }
  .carimbo { display:inline-block; border:3px double #7a2e22; color:#7a2e22; padding:2px 12px;
    transform:rotate(-3deg); letter-spacing:2px; font-weight:bold; margin-bottom:8px; }
  .erro { color:#7a2e22; font-weight:bold; }
  .aviso { margin-top:20px; text-align:center; font-size:14px; color:#e8d9a8;
    border:1px solid #c9a24d; padding:10px 16px; background:rgba(0,0,0,.35); }
</style>
</head>
<body>
<div class="pregao">
  <div class="letreiro"><div class="placa">
    <h1>PREGÃO · ARA 920</h1>
    <p>Economia &amp; Mercados — a fita conta o que a série fez</p>
  </div></div>

  <div class="fita" aria-label="Fita ticker com os últimos pregões da série fictícia">
    <div class="corre">` + fita.String() + `</div>
  </div>

  <section class="quadro">
    <h2>QUADRO DE COTAÇÕES — SÉRIE FICTÍCIA DA DEMO</h2>
    <p class="sub">60 fechamentos inventados (` + a.Inicio + ` a ` + a.Fim + `) · não é cotação real · sem dados ao vivo</p>
    <div class="colunas">
      <div>
        <table>
          <tr><td>Fechamento</td><td class="num">` + numero(a.Primeiro) + ` → <span class="destaque">` + numero(a.Ultimo) + `</span></td></tr>
          <tr><td>Retorno total</td><td class="num destaque">` + percentual(a.RetornoTotal) + `</td></tr>
          <tr><td>Retorno log total</td><td class="num">` + percentual(a.RetornoLogTotal) + `</td></tr>
          <tr><td>Volatilidade anualizada</td><td class="num destaque">` + percentualSemSinal(a.VolatilidadeAnualizada) + `</td></tr>
          <tr><td>Volatilidade diária (×√252)</td><td class="num">` + percentualSemSinal(a.VolatilidadeDiaria) + `</td></tr>
          <tr><td>Média curta (5)</td><td class="num">` + numero(a.MediaCurta) + `</td></tr>
          <tr><td>Média longa (20)</td><td class="num">` + numero(a.MediaLonga) + `</td></tr>
          <tr><td>Drawdown máximo</td><td class="num destaque">` + percentual(a.DrawdownMaximo) + `</td></tr>
          <tr><td>Drawdown atual</td><td class="num">` + percentual(a.DrawdownAtual) + `</td></tr>
          <tr><td>Melhor dia</td><td class="num">` + percentual(a.MelhorDia.Retorno) + ` (` + a.MelhorDia.Data + `)</td></tr>
          <tr><td>Pior dia</td><td class="num">` + percentual(a.PiorDia.Retorno) + ` (` + a.PiorDia.Data + `)</td></tr>
        </table>
        <ul class="cruz">` + cruzamentos.String() + `</ul>
      </div>
      <div>
        <svg viewBox="0 0 430 160" width="100%" role="img" aria-label="Linha da série fictícia com as médias móveis">
          <polyline fill="none" stroke="#d98a76" stroke-width="2" points="` + linhaMedia(ml) + `"/>
          <polyline fill="none" stroke="#e3b83c" stroke-width="2" points="` + linhaMedia(mc) + `"/>
          <polyline fill="none" stroke="#f2e7c9" stroke-width="2.4" points="` + linha.String() + `"/>
        </svg>
        <p class="legenda">creme: fechamento · dourado: média curta (5) · terracota: média longa (20) · pico ` + a.PicoData + ` → vale ` + a.ValeData + `</p>
        <table>
          <tr><th>pregão</th><th class="num">fechamento</th><th class="num">retorno</th></tr>
          ` + ultimos.String() + `
        </table>
      </div>
    </div>
  </section>

  <section class="boleta">
    <h2>BOLETA DE ANÁLISE</h2>
    <p>Cole a sua série CSV local (data,fechamento) ou escolha o arquivo — ela é lida
       só nesta máquina e nada é gravado. Aceita também “;” com decimal em vírgula.</p>
    <textarea id="csv" spellcheck="false">data,fechamento
2026-01-05,100.00
2026-01-06,102.65
2026-01-07,104.94</textarea>
    <div class="campos">
      <label>arquivo CSV<input type="file" id="arquivo" accept=".csv,text/csv,text/plain"></label>
      <label>média curta (pregões)<input type="number" id="curta" value="5" min="1"></label>
      <label>média longa (pregões)<input type="number" id="longa" value="20" min="2"></label>
      <button id="analisar" type="button">Ler a fita</button>
    </div>
    <div id="resultado"></div>
  </section>

  <p class="aviso">⚠ Os dados de exemplo são <b>fictícios</b>. Este pregão descreve o passado de uma
  série local — <b>não é recomendação de investimento</b>, não prevê preços e não usa dados ao vivo nem rede.</p>
</div>
<script>
const pct = v => (v < 0 ? "-" : "+") + Math.abs(v*100).toFixed(2).replace(".", ",") + "%";
const num = v => v.toFixed(2).replace(".", ",");
document.getElementById("arquivo").addEventListener("change", ev => {
  const f = ev.target.files[0];
  if (f) f.text().then(t => document.getElementById("csv").value = t);
});
document.getElementById("analisar").addEventListener("click", async () => {
  const caixa = document.getElementById("resultado");
  caixa.innerHTML = "<p>Passando a fita pela máquina…</p>";
  try {
    const r = await fetch("/api/analisar", {method:"POST", headers:{"Content-Type":"application/json"},
      body: JSON.stringify({csv: document.getElementById("csv").value,
        curta: Number(document.getElementById("curta").value),
        longa: Number(document.getElementById("longa").value)})});
    const dados = await r.json();
    if (!r.ok) { caixa.innerHTML = '<p class="erro">A fita rasgou: ' + dados.erro + "</p>"; return; }
    const a = dados.analise;
    let cruz = a.cruzamentos.length
      ? a.cruzamentos.map(c => "<li>" + c.data + " — cruzamento de <b>" + c.tipo + "</b> (curta " + num(c.media_curta) + " · longa " + num(c.media_longa) + ")</li>").join("")
      : "<li>nenhum cruzamento no período</li>";
    caixa.innerHTML = '<span class="carimbo">LIDO NO PREGÃO</span>' +
      "<table>" +
      "<tr><td>Período</td><td class='num'>" + a.inicio + " a " + a.fim + " (" + a.pontos + " pregões)</td></tr>" +
      "<tr><td>Fechamento</td><td class='num'>" + num(a.primeiro_fechamento) + " → " + num(a.ultimo_fechamento) + "</td></tr>" +
      "<tr><td>Retorno total</td><td class='num'><b>" + pct(a.retorno_total) + "</b></td></tr>" +
      "<tr><td>Volatilidade anualizada (×√" + a.fator_anualizacao + ")</td><td class='num'><b>" + num(a.volatilidade_anualizada*100) + "%</b></td></tr>" +
      "<tr><td>Média curta (" + a.janela_curta + ") / longa (" + a.janela_longa + ")</td><td class='num'>" + num(a.media_curta) + " / " + num(a.media_longa) + "</td></tr>" +
      "<tr><td>Drawdown máximo</td><td class='num'><b>" + pct(a.drawdown_maximo) + "</b> (" + a.pico_data + " → " + a.vale_data + ")</td></tr>" +
      "<tr><td>Drawdown atual</td><td class='num'>" + pct(a.drawdown_atual) + "</td></tr>" +
      "<tr><td>Melhor / pior dia</td><td class='num'>" + pct(a.melhor_dia.retorno) + " (" + a.melhor_dia.data + ") / " + pct(a.pior_dia.retorno) + " (" + a.pior_dia.data + ")</td></tr>" +
      "</table><ul class='cruz'>" + cruz + "</ul>" +
      "<p><em>" + dados.aviso + "</em></p>";
  } catch (e) {
    caixa.innerHTML = '<p class="erro">Sem linha com o pregão local: ' + e + "</p>";
  }
});
</script>
</body>
</html>
`
}

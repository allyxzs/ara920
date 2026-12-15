package main

import (
	"fmt"
	"math"
	"strings"
)

// graficoSVG desenha a série com as médias móveis curta e longa.
// Determinístico byte a byte: sem relógio, sem aleatoriedade.
func graficoSVG(pontos []Ponto, curta, longa int, titulo string) (string, error) {
	a, err := Analisar(pontos, curta, longa)
	if err != nil {
		return "", err
	}
	const (
		largura, altura      = 820, 460
		esq, dir, topo, base = 70.0, 790.0, 64.0, 392.0
	)
	minimo, maximo := a.Minimo, a.Maximo
	folga := (maximo - minimo) * 0.08
	if folga == 0 {
		folga = 1
	}
	minimo -= folga
	maximo += folga
	x := func(i int) float64 {
		return esq + (dir-esq)*float64(i)/float64(len(pontos)-1)
	}
	y := func(v float64) float64 {
		return base - (base-topo)*(v-minimo)/(maximo-minimo)
	}
	linha := func(valores []float64) string {
		var partes []string
		for i, v := range valores {
			if math.IsNaN(v) {
				continue
			}
			partes = append(partes, fmt.Sprintf("%.2f,%.2f", x(i), y(v)))
		}
		return strings.Join(partes, " ")
	}
	fechamentos := make([]float64, len(pontos))
	for i, p := range pontos {
		fechamentos[i] = p.Fechamento
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#f4ecd8"/>` + "\n")
	b.WriteString(`<rect x="10" y="10" width="800" height="440" fill="none" stroke="#8a6d3b" stroke-width="3"/>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="38" text-anchor="middle" font-family="Georgia,serif" font-size="21" font-weight="bold" fill="#2e4634">%s</text>`+"\n", escaparXML(titulo))
	// grade horizontal com 4 linhas e rótulos de preço
	for g := 0; g <= 4; g++ {
		v := minimo + (maximo-minimo)*float64(g)/4
		fmt.Fprintf(&b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#d8cba6" stroke-width="1"/>`+"\n", esq, y(v), dir, y(v))
		fmt.Fprintf(&b, `<text x="%.2f" y="%.2f" text-anchor="end" font-family="Georgia,serif" font-size="12" fill="#5c4a26">%s</text>`+"\n", esq-8, y(v)+4, numero(v))
	}
	fmt.Fprintf(&b, `<polyline fill="none" stroke="#b3543f" stroke-width="2" points="%s"/>`+"\n", linha(MediasMoveis(pontos, longa)))
	fmt.Fprintf(&b, `<polyline fill="none" stroke="#c9971f" stroke-width="2" points="%s"/>`+"\n", linha(MediasMoveis(pontos, curta)))
	fmt.Fprintf(&b, `<polyline fill="none" stroke="#2e4634" stroke-width="2.6" points="%s"/>`+"\n", linha(fechamentos))
	// marcadores de cruzamento
	for _, c := range a.Cruzamentos {
		for i, p := range pontos {
			if p.Data == c.Data {
				fmt.Fprintf(&b, `<circle cx="%.2f" cy="%.2f" r="5" fill="none" stroke="#7a2e22" stroke-width="2"/>`+"\n", x(i), y(c.MediaCurta))
			}
		}
	}
	fmt.Fprintf(&b, `<text x="%.2f" y="416" font-family="Georgia,serif" font-size="12" fill="#5c4a26">%s</text>`+"\n", esq, a.Inicio)
	fmt.Fprintf(&b, `<text x="%.2f" y="416" text-anchor="end" font-family="Georgia,serif" font-size="12" fill="#5c4a26">%s</text>`+"\n", dir, a.Fim)
	fmt.Fprintf(&b, `<text x="70" y="440" font-family="Georgia,serif" font-size="13" fill="#2e4634">— fechamento</text>`+"\n")
	fmt.Fprintf(&b, `<text x="220" y="440" font-family="Georgia,serif" font-size="13" fill="#c9971f">— média curta (%d)</text>`+"\n", curta)
	fmt.Fprintf(&b, `<text x="400" y="440" font-family="Georgia,serif" font-size="13" fill="#b3543f">— média longa (%d)</text>`+"\n", longa)
	fmt.Fprintf(&b, `<text x="790" y="440" text-anchor="end" font-family="Georgia,serif" font-size="12" font-style="italic" fill="#5c4a26">○ cruzamento · sem recomendação de investimento</text>`+"\n")
	b.WriteString("</svg>\n")
	return b.String(), nil
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

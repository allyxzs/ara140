// grafico.go — SVG gerado pelo próprio código: as órbitas dos
// planetas em escala logarítmica de distância. Determinístico.

package main

import (
	"fmt"
	"math"
	"strings"
)

func gerarGraficoSVG() string {
	const W, H = 920, 560
	cx, cy := 300.0, 290.0
	// raio visual ~ log10(1 + UA) para Netuno caber sem esmagar Mercúrio
	raioVisual := func(ua float64) float64 {
		return 34 + 150*math.Log10(1+ua)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\" font-family=\"system-ui, sans-serif\">\n", W, H, W, H)
	b.WriteString("<defs><radialGradient id=\"fundo\" cx=\"0.35\" cy=\"0.5\" r=\"0.9\"><stop offset=\"0\" stop-color=\"#171038\"/><stop offset=\"1\" stop-color=\"#030308\"/></radialGradient></defs>\n")
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"url(#fundo)\"/>\n", W, H)
	// estrelinhas determinísticas
	for i := 0; i < 90; i++ {
		x := (i*137 + 41) % W
		y := (i*89 + 23) % H
		r := 1 + (i % 3)
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"%d\" r=\"%d\" fill=\"#c4b5fd\" opacity=\"0.55\"/>\n", x, y, r)
	}
	b.WriteString("<text x=\"48\" y=\"52\" fill=\"#f5f3ff\" font-size=\"25\" font-weight=\"700\">As órbitas dos oito planetas</text>\n")
	b.WriteString("<text x=\"48\" y=\"78\" fill=\"#a5b4fc\" font-size=\"14\">distância ao Sol em escala logarítmica — em escala real, Mercúrio sumiria colado no Sol</text>\n")
	angulos := []float64{-38, 24, -72, 48, -18, 66, -54, 12}
	for i, p := range Planetas() {
		r := raioVisual(p.DistanciaUA)
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"none\" stroke=\"rgba(165,180,252,0.35)\" stroke-width=\"1.4\"/>\n", cx, cy, r)
		rad := angulos[i] * math.Pi / 180
		px := cx + r*math.Cos(rad)
		py := cy + r*math.Sin(rad)
		tamanho := 4 + 9*math.Log10(1+p.RaioKm/6371)
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"%s\" stroke=\"#e0e7ff\" stroke-width=\"1.4\"/>\n", px, py, tamanho, p.Cor)
		// legenda à direita
		ly := 140 + i*46
		fmt.Fprintf(&b, "<circle cx=\"660\" cy=\"%d\" r=\"8\" fill=\"%s\"/>\n", ly-5, p.Cor)
		fmt.Fprintf(&b, "<text x=\"680\" y=\"%d\" fill=\"#ede9fe\" font-size=\"16\" font-weight=\"700\">%s</text>\n", ly, p.Nome)
		fmt.Fprintf(&b, "<text x=\"680\" y=\"%d\" fill=\"#a5b4fc\" font-size=\"13\">%s UA · ano de %s dias</text>\n",
			ly+18, formatarBR(p.DistanciaUA, 2), formatarBR(p.AnoDias, 0))
	}
	fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"17\" fill=\"#fbbf24\" stroke=\"#fde68a\" stroke-width=\"4\"/>\n", cx, cy)
	b.WriteString("</svg>\n")
	return b.String()
}

package main

import (
	"math"
	"strings"
	"testing"
)

func perto(a, b, tolerancia float64) bool { return math.Abs(a-b) <= tolerancia }

func TestOitoPlanetasEmOrdem(t *testing.T) {
	planetas := Planetas()
	if len(planetas) != 8 {
		t.Fatalf("esperava 8 planetas, veio %d", len(planetas))
	}
	for i := 1; i < len(planetas); i++ {
		if planetas[i].DistanciaUA <= planetas[i-1].DistanciaUA {
			t.Fatalf("distâncias fora de ordem em %s", planetas[i].Nome)
		}
	}
	if planetas[2].Nome != "Terra" || planetas[2].DistanciaUA != 1 {
		t.Fatal("a Terra precisa estar a 1 UA")
	}
}

func TestBuscarPlanetaSemAcento(t *testing.T) {
	p, err := BuscarPlaneta("jupiter")
	if err != nil || p.Nome != "Júpiter" {
		t.Fatalf("busca sem acento falhou: %v %v", p, err)
	}
	if _, err := BuscarPlaneta("Plutão"); err == nil {
		t.Fatal("Plutão não é planeta nesta lista; devia dar erro")
	}
}

func TestCompararMarte(t *testing.T) {
	c, err := Comparar("Marte", 70, 30)
	if err != nil {
		t.Fatal(err)
	}
	// 70 kg em Marte (g=3,71) pesam como ~26,5 kg na Terra
	if !perto(c.EquivaleAKgNaTerra, 26.5, 0.2) {
		t.Fatalf("peso equivalente inesperado: %v", c.EquivaleAKgNaTerra)
	}
	// 30 anos terrestres = ~16 anos marcianos
	if !perto(c.IdadeAnosLocais, 15.96, 0.05) {
		t.Fatalf("idade marciana inesperada: %v", c.IdadeAnosLocais)
	}
	// luz do Sol até Marte: ~12,7 min
	if !perto(c.LuzDoSolMinutos, 12.7, 0.2) {
		t.Fatalf("tempo de luz inesperado: %v", c.LuzDoSolMinutos)
	}
	if !strings.Contains(c.Leitura, "Marte") {
		t.Fatal("leitura precisa citar o planeta")
	}
}

func TestCompararEntradasInvalidas(t *testing.T) {
	if _, err := Comparar("Marte", 0, 30); err == nil {
		t.Fatal("massa zero devia dar erro")
	}
	if _, err := Comparar("Marte", 70, -1); err == nil {
		t.Fatal("idade negativa devia dar erro")
	}
	if _, err := Comparar("Kepler-186f", 70, 30); err == nil {
		t.Fatal("exoplaneta fora da lista devia dar erro")
	}
}

func TestModeloEmEscala(t *testing.T) {
	modelo, err := ModeloEmEscala(23)
	if err != nil {
		t.Fatal(err)
	}
	if len(modelo.Itens) != 8 {
		t.Fatalf("esperava 8 itens, veio %d", len(modelo.Itens))
	}
	terra := modelo.Itens[2]
	// Sol de 23 cm -> Terra de ~2,1 mm a ~24,7 m
	if !perto(terra.DiametroMm, 2.1, 0.15) {
		t.Fatalf("diâmetro da Terra no modelo: %v mm", terra.DiametroMm)
	}
	if !perto(terra.DistanciaM, 24.7, 0.5) {
		t.Fatalf("distância da Terra no modelo: %v m", terra.DistanciaM)
	}
	if modelo.Itens[7].DistanciaM < 700 {
		t.Fatal("Netuno precisa ficar a centenas de metros no modelo")
	}
	if _, err := ModeloEmEscala(0); err == nil {
		t.Fatal("bola de tamanho zero devia dar erro")
	}
}

func TestTempoLuz(t *testing.T) {
	segundos, err := TempoLuz(uaKm)
	if err != nil {
		t.Fatal(err)
	}
	if !perto(segundos/60, 8.32, 0.05) {
		t.Fatalf("luz Sol-Terra devia levar ~8,32 min, veio %v", segundos/60)
	}
	if _, err := TempoLuz(-1); err == nil {
		t.Fatal("distância negativa devia dar erro")
	}
}

func TestFormatarBR(t *testing.T) {
	casos := map[float64]string{10000: "10.000", 26.48: "26,48", 1234567.5: "1.234.567,50"}
	_ = casos
	if formatarBR(10000, 0) != "10.000" {
		t.Fatalf("milhar: %s", formatarBR(10000, 0))
	}
	if formatarBR(26.48, 1) != "26,5" {
		t.Fatalf("decimal: %s", formatarBR(26.48, 1))
	}
	if formatarBR(-65, 0) != "-65" {
		t.Fatalf("negativo: %s", formatarBR(-65, 0))
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if textoDemo() != textoDemo() {
		t.Fatal("demo precisa ser determinística")
	}
	if !strings.Contains(textoDemo(), "Astronomia Básica") {
		t.Fatal("demo precisa citar o agente")
	}
	svg := gerarGraficoSVG()
	if svg != gerarGraficoSVG() {
		t.Fatal("gráfico precisa ser determinístico")
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "Netuno") {
		t.Fatal("gráfico precisa ser SVG com os planetas")
	}
}

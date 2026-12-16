// planetas.go — núcleo do ARA 140 · Astronomia Básica.
// Céu, planetas e escalas do universo: os oito planetas com dados
// reais, peso e idade em cada um, tempo que a luz leva e um modelo
// em escala para sentir o tamanho das distâncias.

package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	velocidadeLuzKmS = 299792.458
	uaKm             = 149_597_870.7 // unidade astronômica em km
	anoLuzKm         = 9.4607e12
	gravidadeTerra   = 9.80665
)

type Planeta struct {
	Nome            string  `json:"nome"`
	Cor             string  `json:"cor"`
	DistanciaUA     float64 `json:"distanciaUA"`
	RaioKm          float64 `json:"raioKm"`
	Gravidade       float64 `json:"gravidadeMs2"`
	DiaHoras        float64 `json:"diaHoras"`
	AnoDias         float64 `json:"anoDias"`
	Luas            int     `json:"luas"`
	TemperaturaC    float64 `json:"temperaturaMediaC"`
	Fato            string  `json:"fato"`
}

var planetas = []Planeta{
	{"Mercúrio", "#b8a89a", 0.387, 2439.7, 3.70, 1407.6, 88.0, 0, 167, "Um dia solar em Mercúrio dura 176 dias terrestres: dois anos mercurianos."},
	{"Vênus", "#e8c07d", 0.723, 6051.8, 8.87, -2802.0, 224.7, 0, 464, "Vênus gira ao contrário e tão devagar que o dia é mais longo que o ano."},
	{"Terra", "#4f9cf9", 1.000, 6371.0, 9.81, 24.0, 365.25, 1, 15, "O único planeta conhecido com vida — e com oceanos líquidos na superfície."},
	{"Marte", "#e07a4f", 1.524, 3389.5, 3.71, 24.7, 687.0, 2, -65, "O Monte Olimpo, em Marte, tem quase o triplo da altura do Everest."},
	{"Júpiter", "#d9b48c", 5.203, 69911.0, 24.79, 9.9, 4331.0, 95, -110, "Cabem mais de 1.300 Terras dentro de Júpiter; a Grande Mancha é uma tempestade maior que a Terra."},
	{"Saturno", "#e3cf9e", 9.537, 58232.0, 10.44, 10.7, 10747.0, 146, -140, "Saturno é tão leve que flutuaria numa banheira gigante: densidade menor que a da água."},
	{"Urano", "#8fd8dd", 19.19, 25362.0, 8.87, -17.2, 30589.0, 28, -195, "Urano gira deitado, com o eixo inclinado a 98°: rola pela órbita como uma bola."},
	{"Netuno", "#5f7df9", 30.07, 24622.0, 11.15, 16.1, 59800.0, 16, -200, "Os ventos de Netuno passam de 2.000 km/h, os mais rápidos do Sistema Solar."},
}

func Planetas() []Planeta {
	copia := make([]Planeta, len(planetas))
	copy(copia, planetas)
	return copia
}

func normalizar(texto string) string {
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a",
		"é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o",
		"ú", "u", "ç", "c",
	)
	return replacer.Replace(strings.ToLower(strings.TrimSpace(texto)))
}

func BuscarPlaneta(nome string) (Planeta, error) {
	alvo := normalizar(nome)
	for _, p := range planetas {
		if normalizar(p.Nome) == alvo {
			return p, nil
		}
	}
	return Planeta{}, fmt.Errorf("planeta desconhecido: %q (tente Mercúrio, Vênus, Terra, Marte, Júpiter, Saturno, Urano ou Netuno)", nome)
}

type Comparacao struct {
	Planeta             Planeta `json:"planeta"`
	MassaKg             float64 `json:"massaKg"`
	PesoNaTerraN        float64 `json:"pesoNaTerraN"`
	PesoNoPlanetaN      float64 `json:"pesoNoPlanetaN"`
	EquivaleAKgNaTerra  float64 `json:"equivaleAKgNaTerra"`
	IdadeAnosTerrestres float64 `json:"idadeAnosTerrestres"`
	IdadeAnosLocais     float64 `json:"idadeAnosLocais"`
	LuzDoSolMinutos     float64 `json:"luzDoSolMinutos"`
	DistanciaKm         float64 `json:"distanciaKm"`
	Leitura             string  `json:"leitura"`
}

func Comparar(nome string, massaKg, idadeAnos float64) (Comparacao, error) {
	planeta, err := BuscarPlaneta(nome)
	if err != nil {
		return Comparacao{}, err
	}
	if massaKg <= 0 {
		return Comparacao{}, errors.New("massaKg precisa ser maior que zero")
	}
	if idadeAnos < 0 {
		return Comparacao{}, errors.New("idadeAnos não pode ser negativa")
	}
	idadeLocal := idadeAnos * 365.25 / planeta.AnoDias
	luzMin := planeta.DistanciaUA * uaKm / velocidadeLuzKmS / 60
	leitura := fmt.Sprintf(
		"Em %s, quem tem %s kg na Terra sente o peso de %s kg; %s anos terrestres viram %s anos locais, e a luz do Sol leva %s minutos para chegar lá.",
		planeta.Nome,
		formatarBR(massaKg, 0),
		formatarBR(massaKg*planeta.Gravidade/gravidadeTerra, 1),
		formatarBR(idadeAnos, 0),
		formatarBR(idadeLocal, 2),
		formatarBR(luzMin, 1),
	)
	return Comparacao{
		Planeta:             planeta,
		MassaKg:             massaKg,
		PesoNaTerraN:        arredondar(massaKg*gravidadeTerra, 2),
		PesoNoPlanetaN:      arredondar(massaKg*planeta.Gravidade, 2),
		EquivaleAKgNaTerra:  arredondar(massaKg*planeta.Gravidade/gravidadeTerra, 2),
		IdadeAnosTerrestres: idadeAnos,
		IdadeAnosLocais:     arredondar(idadeLocal, 4),
		LuzDoSolMinutos:     arredondar(luzMin, 2),
		DistanciaKm:         planeta.DistanciaUA * uaKm,
		Leitura:             leitura,
	}, nil
}

// Escala: se o Sol fosse uma bola do diâmetro dado (cm), onde ficaria
// cada planeta e qual seria o tamanho dele no modelo?
type ModeloEscala struct {
	DiametroSolCm float64       `json:"diametroSolCm"`
	Itens         []ItemEscala  `json:"itens"`
	Leitura       string        `json:"leitura"`
}

type ItemEscala struct {
	Nome          string  `json:"nome"`
	DistanciaM    float64 `json:"distanciaM"`
	DiametroMm    float64 `json:"diametroMm"`
}

const raioSolKm = 695_700.0

func ModeloEmEscala(diametroSolCm float64) (ModeloEscala, error) {
	if diametroSolCm <= 0 {
		return ModeloEscala{}, errors.New("diametroSolCm precisa ser maior que zero")
	}
	// fator: metros do modelo por km real
	fator := (diametroSolCm / 100) / (2 * raioSolKm)
	itens := make([]ItemEscala, 0, len(planetas))
	for _, p := range planetas {
		itens = append(itens, ItemEscala{
			Nome:       p.Nome,
			DistanciaM: arredondar(p.DistanciaUA*uaKm*fator, 2),
			DiametroMm: arredondar(2*p.RaioKm*fator*1000, 2),
		})
	}
	terra := itens[2]
	netuno := itens[len(itens)-1]
	return ModeloEscala{
		DiametroSolCm: diametroSolCm,
		Itens:         itens,
		Leitura: fmt.Sprintf(
			"Com o Sol do tamanho de uma bola de %s cm, a Terra seria uma bolinha de %s mm a %s m de distância — e Netuno ficaria a %s m, quase um quarteirão.",
			formatarBR(diametroSolCm, 0),
			formatarBR(terra.DiametroMm, 1),
			formatarBR(terra.DistanciaM, 1),
			formatarBR(netuno.DistanciaM, 0),
		),
	}, nil
}

// TempoLuz converte uma distância em km para o tempo que a luz leva.
func TempoLuz(distanciaKm float64) (segundos float64, err error) {
	if distanciaKm < 0 {
		return 0, errors.New("distância não pode ser negativa")
	}
	return distanciaKm / velocidadeLuzKmS, nil
}

func arredondar(v float64, casas int) float64 {
	f := math.Pow(10, float64(casas))
	return math.Round(v*f) / f
}

// formatarBR formata com vírgula decimal e ponto de milhar.
func formatarBR(v float64, casas int) string {
	texto := fmt.Sprintf("%.*f", casas, v)
	sinal := ""
	if strings.HasPrefix(texto, "-") {
		sinal = "-"
		texto = texto[1:]
	}
	inteiro, fracao := texto, ""
	if i := strings.Index(texto, "."); i >= 0 {
		inteiro, fracao = texto[:i], texto[i+1:]
	}
	var agrupado strings.Builder
	for i, c := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			agrupado.WriteByte('.')
		}
		agrupado.WriteRune(c)
	}
	if fracao != "" {
		return sinal + agrupado.String() + "," + fracao
	}
	return sinal + agrupado.String()
}

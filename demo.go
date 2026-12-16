// demo.go — demonstração determinística e offline do ARA 140.

package main

import "fmt"

const dataReferencia = "2026-12-16"

type ResultadoDemo struct {
	Agente         string     `json:"agente"`
	DataReferencia string     `json:"dataReferencia"`
	Marte          Comparacao `json:"marte"`
	Jupiter        Comparacao `json:"jupiter"`
	Modelo         ModeloEscala `json:"modelo"`
	Leitura        []string   `json:"leitura"`
}

func executarDemo() ResultadoDemo {
	marte, _ := Comparar("Marte", 70, 30)
	jupiter, _ := Comparar("Júpiter", 70, 30)
	modelo, _ := ModeloEmEscala(23) // bola de basquete
	return ResultadoDemo{
		Agente:         "ara140",
		DataReferencia: dataReferencia,
		Marte:          marte,
		Jupiter:        jupiter,
		Modelo:         modelo,
		Leitura: []string{
			marte.Leitura,
			jupiter.Leitura,
			modelo.Leitura,
			"A luz da estrela mais próxima depois do Sol, Proxima Centauri, leva 4,24 anos para chegar — quando você olha para ela, vê o passado.",
			"Netuno fica a 30 unidades astronômicas: a luz do Sol leva mais de 4 horas para chegar lá, contra 8 minutos até a Terra.",
		},
	}
}

func textoDemo() string {
	d := executarDemo()
	s := "ARA 140 · Astronomia Básica — demonstração (offline, dados fixos)\n"
	s += fmt.Sprintf("Data de referência: %s\n\n", d.DataReferencia)
	for _, linha := range d.Leitura {
		s += "• " + linha + "\n"
	}
	s += "\nDistâncias médias ao Sol; 1 UA = distância média Terra–Sol.\n"
	return s
}

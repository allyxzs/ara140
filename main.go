// main.go — CLI do ARA 140 · Astronomia Básica.
// Comandos: demo · comparar <arquivo.json> · grafico <arquivo.svg> ·
// serve [porta] · --version

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func ajuda() string {
	return fmt.Sprintf(`ARA 140 · Astronomia Básica — céu, planetas e escalas do universo

Uso:
  ara140 demo                        demonstração determinística offline
  ara140 comparar <arquivo.json>     compara você num planeta ({"planeta":"Marte","massaKg":70,"idadeAnos":30})
  ara140 grafico <arquivo.svg>       grava o desenho das órbitas
  ara140 serve [porta]              painel local em 127.0.0.1 (padrão %d)
  ara140 --version                   versão
`, portaPadrao)
}

func compararDoArquivo(caminho string) error {
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		return fmt.Errorf("não consegui ler %s", caminho)
	}
	var entrada struct {
		Planeta   string  `json:"planeta"`
		MassaKg   float64 `json:"massaKg"`
		IdadeAnos float64 `json:"idadeAnos"`
	}
	if err := json.Unmarshal(conteudo, &entrada); err != nil {
		return fmt.Errorf("JSON inválido em %s", caminho)
	}
	resultado, err := Comparar(entrada.Planeta, entrada.MassaKg, entrada.IdadeAnos)
	if err != nil {
		return err
	}
	saida, _ := json.MarshalIndent(resultado, "", "  ")
	fmt.Println(string(saida))
	return nil
}

func executar(args []string) int {
	comando := ""
	if len(args) > 0 {
		comando = args[0]
	}
	resto := args[min(1, len(args)):]
	var err error
	switch comando {
	case "", "--help", "-h", "ajuda":
		fmt.Print(ajuda())
	case "--version", "-v":
		fmt.Printf("ara140 %s\n", versao)
	case "demo":
		fmt.Print(textoDemo())
	case "comparar":
		if len(resto) == 0 {
			err = fmt.Errorf("uso: ara140 comparar <arquivo.json>")
		} else {
			err = compararDoArquivo(resto[0])
		}
	case "grafico":
		if len(resto) == 0 {
			err = fmt.Errorf("uso: ara140 grafico <arquivo.svg>")
		} else {
			err = os.WriteFile(resto[0], []byte(gerarGraficoSVG()), 0o644)
		}
	case "serve":
		porta := portaPadrao
		if len(resto) > 0 {
			porta, err = strconv.Atoi(resto[0])
			if err == nil && (porta < 1 || porta > 65535) {
				err = fmt.Errorf("porta inválida")
			}
		}
		if err == nil {
			err = servir(porta)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n", comando)
		fmt.Fprint(os.Stderr, ajuda())
		return 2
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(executar(os.Args[1:]))
}

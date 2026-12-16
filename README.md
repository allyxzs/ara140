<p align="center"><img src="assets/demo.gif" alt="ARA 140 em ação: os planetas girando em volta do Sol" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 140" width="96"></p>

# ARA 140 · Astronomia Básica

**Céu, planetas e escalas do universo — clique na órbita, sinta a distância.**

Um agente local e privado da família ARA (Fundamentos & Aprendizado)
para passear pelo Sistema Solar: as órbitas desenhadas são o herói da
tela, cada planeta é clicável e a comparação é com você — quanto você
pesaria lá, quantos anos teria, quanto tempo a luz do Sol leva para
chegar. E um slider de escala para o choque de realidade: com o Sol do
tamanho de uma bola de basquete, a Terra é uma bolinha de 2 mm a quase
25 metros de distância.

## O que ele faz

- **Os oito planetas** — distância, raio, gravidade, dia, ano, luas,
  temperatura média e um fato para guardar de cada um.
- **Você, nesse planeta** — peso equivalente e idade em anos locais a
  partir da sua massa e idade terrestres.
- **Tempo de luz** — quanto a luz do Sol demora até cada planeta
  (8 minutos até a Terra, mais de 4 horas até Netuno).
- **Modelo em escala** — se o Sol fosse uma bola de X cm, onde ficaria
  e qual seria o tamanho de cada planeta.

> **Desenho honesto:** as órbitas na tela usam escala logarítmica de
> distância para caberem juntas — em escala real, os planetas internos
> sumiriam colados no Sol. O modelo em escala mostra as proporções
> verdadeiras. Distâncias e períodos são valores médios.

## Demonstração

Saída real de `./bin/ara140 demo` (determinística, offline, dados fixos):

```text
ARA 140 · Astronomia Básica — demonstração (offline, dados fixos)
Data de referência: 2026-12-16

• Em Marte, quem tem 70 kg na Terra sente o peso de 26,5 kg; 30 anos terrestres viram 15,95 anos locais, e a luz do Sol leva 12,7 minutos para chegar lá.
• Em Júpiter, quem tem 70 kg na Terra sente o peso de 177,0 kg; 30 anos terrestres viram 2,53 anos locais, e a luz do Sol leva 43,3 minutos para chegar lá.
• Com o Sol do tamanho de uma bola de 23 cm, a Terra seria uma bolinha de 2,1 mm a 24,7 m de distância — e Netuno ficaria a 744 m, quase um quarteirão.
• A luz da estrela mais próxima depois do Sol, Proxima Centauri, leva 4,24 anos para chegar — quando você olha para ela, vê o passado.
• Netuno fica a 30 unidades astronômicas: a luz do Sol leva mais de 4 horas para chegar lá, contra 8 minutos até a Terra.

Distâncias médias ao Sol; 1 UA = distância média Terra–Sol.
```

<p align="center"><img src="assets/print.png" alt="Painel preto espacial do ARA 140 com as órbitas desenhadas" width="860"></p>

<p align="center"><img src="assets/grafico.svg" alt="Órbitas dos oito planetas geradas pelo próprio código" width="760"></p>

## Como rodar

Requer Go 1.22 ou mais novo. Zero dependências.

```bash
./bin/ara140 demo                        # demonstração offline
./bin/ara140 comparar exemplo/planeta.json
./bin/ara140 grafico assets/grafico.svg  # regenera o desenho das órbitas
./bin/ara140 serve                       # painel em http://127.0.0.1:1400
./bin/ara140 --version
```

O arquivo de exemplo é um JSON simples:
`{"planeta": "Marte", "massaKg": 70, "idadeAnos": 30}` — o nome do
planeta funciona com ou sem acento.

## API local

Com o servidor no ar (só em `127.0.0.1:1400`):

| Rota | O que devolve |
|---|---|
| `GET /` | as órbitas clicáveis e os sliders |
| `GET /api/health` | `{"ok":true,"agente":"ara140","porta":1400}` |
| `GET /api/demo` | os cenários da demonstração em JSON |
| `GET /api/planetas` | os oito planetas com todos os dados |
| `POST /api/comparar` | comparação a partir de `{"planeta","massaKg","idadeAnos"}` |

## Testes

```bash
make test    # go vet + go test ./...
make check   # testes + gráfico byte a byte + demo + exemplo
```

Os testes cobrem a ordem e os dados dos planetas, busca sem acento,
peso/idade/tempo de luz em Marte, o modelo em escala, entradas
inválidas, demo/gráfico determinísticos e o servidor (health, página,
demo, POST e erros).

## Privacidade

Roda 100% na sua máquina: servidor só em `127.0.0.1`, sem rede externa,
sem CDN, sem telemetria e sem dependências.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).

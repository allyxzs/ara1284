<p align="center"><img src="assets/demo.gif" alt="ARA 1284 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1284 logo" width="120"></p>

# ARA 1284 — Simulador de Reuniões

**Arraste os sliders, veja a conta anual — teste cenários e custos de reuniões antes que a agenda faça isso por você.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1284/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1284 simula cenários e custos de reuniões: a partir de participantes, duração, custo carregado por hora, frequência, tempo de preparo, custo de sala, nota de valor 0–10 e a parcela substituível por escrita assíncrona, calcula custo por reunião, custo mensal e anual, pessoas-hora por ano, custo por decisão e um veredito manter / encolher / async / eliminar — além de três alternativas (encurtar 25%, enxugar a sala a 70%, ir para async) com a economia anual de cada uma.

- Sliders de custo em âmbar escuro com custo anual, pessoas-hora e veredito ao vivo
- Barras comparando alternativas: encurtar vs enxugar vs async
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1284](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1284 demo
./bin/ara1284 simulate exemplo/cenarios.json
./bin/ara1284 grafico assets/grafico.svg
./bin/ara1284 serve   # http://127.0.0.1:12840
make check
```

## Demo determinística

```text
ARA 1284 — Meeting Simulator (demo, 2026-12-17)
- All-hands status             28p  60min   1688.33/meeting    87725.80/yr   1576.1 h/yr  verdict async  best async saves 56144.51/yr
- Design critique              14p  90min   1796.67/meeting    43120.00/yr    616.0 h/yr  verdict shrink best trim saves 12320.00/yr
- Legacy steering committee    12p 120min   2750.00/meeting    33000.00/yr    360.0 h/yr  verdict kill   best async saves 18480.00/yr
5 scenarios · annual cost 211232.60 · 3341.9 person-hours/yr · potential saving 102469.87/yr · most expensive All-hands status
```

## Entrada de exemplo

Dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Veja [`exemplo/`](exemplo/)

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1284","porta":12840}` |
| GET | `/api/demo` | simulação da demo determinística |
| POST | `/api/simulate` | simular `{"scenarios":[...]}` |

## Testes

```bash
make test
make check   # vet + testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Suas taxas e cenários nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um simulador local de custo com as taxas e notas de valor que você fornece; o dinheiro fica na unidade da sua taxa por hora. **Não** é contabilidade, folha de pagamento nem recomendação financeira, e reunião barata ainda pode ser a reunião errada.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).

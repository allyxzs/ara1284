<p align="center"><img src="assets/demo.gif" alt="ARA 1284 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1284 logo" width="120"></p>

# ARA 1284 — Simulador de Reuniones

**Mueve los controles, mira la factura anual — prueba escenarios y costos de reuniones antes de que el calendario lo haga por ti.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1284/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1284 simula escenarios y costos de reuniones: a partir de participantes, duración, costo cargado por hora, frecuencia, tiempo de preparación, costo de sala, nota de valor 0–10 y la parte reemplazable por escritura asíncrona, calcula costo por reunión, costo mensual y anual, personas-hora por año, costo por decisión y un veredicto mantener / reducir / async / eliminar — además de tres alternativas (acortar 25%, recortar la sala al 70%, pasar a async) con el ahorro anual de cada una.

- Controles de costo en ámbar oscuro con costo anual, personas-hora y veredicto en vivo
- Barras comparando alternativas: acortar vs recortar vs async
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1284](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1284 demo
./bin/ara1284 simulate exemplo/cenarios.json
./bin/ara1284 grafico assets/grafico.svg
./bin/ara1284 serve   # http://127.0.0.1:12840
make check
```

## Demo determinista

```text
ARA 1284 — Meeting Simulator (demo, 2026-12-17)
- All-hands status             28p  60min   1688.33/meeting    87725.80/yr   1576.1 h/yr  verdict async  best async saves 56144.51/yr
- Design critique              14p  90min   1796.67/meeting    43120.00/yr    616.0 h/yr  verdict shrink best trim saves 12320.00/yr
- Legacy steering committee    12p 120min   2750.00/meeting    33000.00/yr    360.0 h/yr  verdict kill   best async saves 18480.00/yr
5 scenarios · annual cost 211232.60 · 3341.9 person-hours/yr · potential saving 102469.87/yr · most expensive All-hands status
```

## Entrada de ejemplo

Datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Mira [`exemplo/`](exemplo/)

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1284","porta":12840}` |
| GET | `/api/demo` | simulación de la demo determinista |
| POST | `/api/simulate` | simular `{"scenarios":[...]}` |

## Pruebas

```bash
make test
make check   # vet + pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus tarifas y escenarios nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un simulador local de costo con las tarifas y notas de valor que aportas; el dinero queda en la unidad de tu tarifa por hora. **No** es contabilidad, nómina ni asesoría financiera, y una reunión barata puede seguir siendo la reunión equivocada.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).

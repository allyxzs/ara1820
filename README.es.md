<p align="center"><img src="assets/demo.gif" alt="ARA 1820 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1820 logo" width="120"></p>

# ARA 1820 — Hostel and Guesthouse Planner

**Filas de literas y silencio honesto: calidad del sueño antes de elegir dormitorio.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1820/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1820 compara hostales y pensiones por tamaño del dormitorio, taquilla, horario de silencio (cruzando medianoche), toque de queda, cocina, nota y distancia, con puntuación de sueño 0–100 y avisos de dormitorios grandes o sin taquilla.

- Panel oscuro premium con metáfora, acento e interacción propios (clic en tarjetas, filtro de precio)
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo offline determinista
- Gráfico de puntuaciones (`assets/grafico.svg`) generado por el propio código

## Interfaz

![ARA 1820](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1820 demo
./bin/ara1820 plan exemplo/hostels.json
./bin/ara1820 grafico assets/grafico.svg
./bin/ara1820 serve   # http://127.0.0.1:18200
make check
```

## Demo determinista

```text
ARA 1820 — Hostel and Guesthouse Planner (demo, 2026-12-18)
- Pousada do Farol         96.7
- Casa Amarela Hostel      93.5
- Backpackers Vila         87.2
- Hostel Estrada Velha     50.1
- Mega Dorm Central        43.1
5 options · best: Pousada do Farol · average score 74.1
```

## Entrada de ejemplo

Ver [`exemplo/`](exemplo/): datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente offline. Edítalos con tus números.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1820","porta":18200}` |
| GET | `/api/demo` | deterministic demo ranking |
| POST | `/api/plan` | analyze your JSON (same shape as `exemplo/hostels.json`) |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1:18200`, offline, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. Interfaz trilingüe (EN por defecto, PT, ES) con preferencia guardada en `localStorage`.

## Límites honestos

Los datos de dormitorio, taquilla y silencio son los que aportas: nada se consulta en vivo y no se reserva ninguna cama. Confirma silencio, toque de queda y tamaño de taquilla con el hostal antes de llegar.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).

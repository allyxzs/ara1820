<p align="center"><img src="assets/demo.gif" alt="ARA 1820 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1820 logo" width="120"></p>

# ARA 1820 — Hostel and Guesthouse Planner

**Fileiras de beliches e silêncio honesto — qualidade do sono antes de escolher o dormitório.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1820/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1820 compara hostels e pousadas por tamanho do dormitório, armário, janela de silêncio (cruzando a meia-noite), toque de recolher, cozinha, nota e distância, com pontuação de sono 0–100 e alertas para dormitórios grandes ou sem armário.

- Dashboard escuro premium com metáfora, acento e interação próprios (clique nos cartões, filtro de preço)
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística
- Gráfico de pontuações (`assets/grafico.svg`) gerado pelo próprio código

## Interface

![ARA 1820](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1820 demo
./bin/ara1820 plan exemplo/hostels.json
./bin/ara1820 grafico assets/grafico.svg
./bin/ara1820 serve   # http://127.0.0.1:18200
make check
```

## Demo determinística

```text
ARA 1820 — Hostel and Guesthouse Planner (demo, 2026-12-18)
- Pousada do Farol         96.7
- Casa Amarela Hostel      93.5
- Backpackers Vila         87.2
- Hostel Estrada Velha     50.1
- Mega Dorm Central        43.1
5 options · best: Pousada do Farol · average score 74.1
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Edite com seus números.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1820","porta":18200}` |
| GET | `/api/demo` | deterministic demo ranking |
| POST | `/api/plan` | analyze your JSON (same shape as `exemplo/hostels.json`) |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:18200`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. Interface trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos

Dados de dormitório, armário e silêncio são os que você fornece — nada é buscado ao vivo e nenhuma cama é reservada. Confirme silêncio, recolher e tamanho do armário com o hostel antes de chegar.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).

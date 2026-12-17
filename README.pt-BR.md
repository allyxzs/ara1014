# ARA 1014 — Laboratório de Oceanos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Simule CO₂, aquecimento, pH e nível do mar num tanque local.

## O que faz

Simula cenários e experimentos de oceanos: entradas de CO2 e temperatura geram curvas de pH e nível do mar ao longo do tempo.

![print](assets/print.png)

## Exemplo da demo

```bash
./bin/ara1014 demo
./bin/ara1014 simular exemplo/cenario.json
```

```json
{
  "agente": "ara1014",
  "phFinal": 7.71,
  "marFinalMm": 295
}
```

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

```bash
./bin/ara1014 grafico assets/grafico.svg
```

## Como rodar

```bash
./bin/ara1014 serve   # http://127.0.0.1:10140
./bin/ara1014 --version
```

Idioma: Go (standard library only, zero dependencies). The web interface is complete in English, Portuguese and Spanish, with a visible EN/PT/ES selector, saved preference (localStorage) and English by default.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1014","porta":10140}`
- `GET /api/demo`
- `POST /api/simular` (see `exemplo/cenario.json`)

## Testes

```bash
make check
```

Tests cover the core logic, the deterministic chart, the three interface languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, usa só a biblioteca padrão, sem rede externa, CDN ou telemetria, e os dados da demo são fictícios e fixos (data de referência 2026-12-17).

## Limites honestos

Modelo educacional simplificado com coeficientes fixos; não é previsão climática nem projeção científica.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).

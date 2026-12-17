# ARA 1014 — Laboratorio de Océanos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Simula CO₂, calentamiento, pH y nivel del mar en un tanque local.

## Qué hace

Simula escenarios y experimentos oceánicos: entradas de CO2 y temperatura generan curvas de pH y nivel del mar en el tiempo.

![print](assets/print.png)

## Ejemplo de la demo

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

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

```bash
./bin/ara1014 grafico assets/grafico.svg
```

## Cómo ejecutar

```bash
./bin/ara1014 serve   # http://127.0.0.1:10140
./bin/ara1014 --version
```

Idioma: Go (standard library only, zero dependencies). The web interface is complete in English, Portuguese and Spanish, with a visible EN/PT/ES selector, saved preference (localStorage) and English by default.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1014","porta":10140}`
- `GET /api/demo`
- `POST /api/simular` (see `exemplo/cenario.json`)

## Pruebas

```bash
make check
```

Tests cover the core logic, the deterministic chart, the three interface languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1`, usa solo la biblioteca estándar, sin red externa, CDN ni telemetría, y los datos de la demo son ficticios y fijos (fecha de referencia 2026-12-17).

## Límites honestos

Modelo educativo simplificado con coeficientes fijos; no es un pronóstico climático ni una proyección científica.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).

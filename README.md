![demo](assets/demo.gif)

# ara1728 · Beach Volleyball Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![logo](assets/logo.svg)

> Two players, one notebook: wind, sun and side-out math.

Local notebook for beach volleyball pairs: wind and sun adjustments, serve targets and defensive splits from your side-out and attack numbers.

## What it does

- Wind and sun adjustments for serve toss and target choice
- Expected rally value from side-out and attack efficiency
- Defensive split and hand-signal plan by opponent profile

- Trilingual interface (EN / PT / ES) with a visible selector, saved preference and English by default.
- Dark premium dashboard — sand court pairs — accent `#22d3ee`.
- Go, standard library only, zero dependencies, fully offline.

## Real demo example

Example input (`exemplo/partida.json`):

```json
{
  "windKmh": 14,
  "windDir": "head",
  "sun": "front",
  "sideOutPct": 58,
  "attackPct": 46,
  "opponent": "floatServe",
  "pairStyle": "blockerDefender"
}
```

Demo output (offline, fixed fictional data):

```text
{
  "expectedRallyValue": 0.534,
  "windKmh": 14,
  "serveTarget": "deep middle, let the headwind hold the ball in",
  "tossAdjustCm": 19.6,
  "defensiveSplitPct": 38,
  "blockCall": "block line, defender owns the cross and the short",
  "sideOutGrade": "solid",
  "recommendations": [
    "Serve target: deep middle, let the headwind hold the ball in.",
    "Defensive split 38/62 with hand signals before every serve.",
    "Sun in our eyes: setter calls the ball early and the defender wears the cap low.",
    "Side-out is holding: add a second-tempo option once per rotation to keep the block honest."
  ]
}
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

```sh
./bin/ara1728 demo
./bin/ara1728 notebook exemplo/partida.json
./bin/ara1728 grafico assets/grafico.svg
./bin/ara1728 serve   # http://127.0.0.1:17280
```

## Local API

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | `{"ok":true,"agente":"ara1728","porta":17280}` |
| `GET /api/demo` | Deterministic offline demo result |
| `POST /api/notebook` | Main analysis, JSON in / JSON out |

## Tests

```sh
make check
```

Trilingual checks verify the EN/PT/ES dictionaries share the same keys, the language selector persists in localStorage, and the three READMEs link to each other. `make check` also diffs the deterministic chart.

## Privacy

Everything runs on your machine. The server binds only to `127.0.0.1:17280`, uses only the standard library, has zero dependencies, no account, no cloud and no telemetry. Your inputs never leave the computer.

## Honest limits

This is a planning aid, not medical advice and not a substitute for a qualified coach, referee or official competition rules. Estimates are simple transparent heuristics from the numbers you enter; small samples are flagged instead of dressed up as precision. Stop and seek professional care if you feel pain.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).

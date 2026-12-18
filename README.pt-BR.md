![demo](assets/demo.gif)

# ara1728 · Beach Volleyball Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![logo](assets/logo.svg)

> Dois jogadores, um caderno: vento, sol e matemática do side-out.

Caderno local para duplas de vôlei de praia: ajustes de vento e sol, alvos de saque e divisão defensiva a partir dos seus números de side-out e ataque.

## O que faz

- Ajustes de vento e sol para lançamento e alvo do saque
- Valor esperado do rally a partir de side-out e eficiência de ataque
- Divisão defensiva e sinais de mão por perfil do adversário

- Trilingual interface (EN / PT / ES) with a visible selector, saved preference and English by default.
- Dark premium dashboard — sand court pairs — accent `#22d3ee`.
- Go, standard library only, zero dependencies, fully offline.

## Exemplo real da demo

Entrada de exemplo (`exemplo/partida.json`):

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

Saída da demo (offline, dados fictícios fixos):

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

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1728 demo
./bin/ara1728 notebook exemplo/partida.json
./bin/ara1728 grafico assets/grafico.svg
./bin/ara1728 serve   # http://127.0.0.1:17280
```

## API local

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | `{"ok":true,"agente":"ara1728","porta":17280}` |
| `GET /api/demo` | Deterministic offline demo result |
| `POST /api/notebook` | Main analysis, JSON in / JSON out |

## Testes

```sh
make check
```

Os testes trilíngues verificam que os dicionários EN/PT/ES têm as mesmas chaves, que o seletor de idioma persiste em localStorage e que os três READMEs se linkam. O `make check` também confere o gráfico determinístico com diff.

## Privacidade

Tudo roda na sua máquina. O servidor escuta só em `127.0.0.1:17280`, usa apenas a biblioteca padrão, tem zero dependências, sem conta, sem nuvem e sem telemetria. Seus dados nunca saem do computador.

## Limites honestos

É um apoio de planejamento, não é orientação médica nem substitui treinador qualificado, arbitragem ou regras oficiais de competição. As estimativas são heurísticas simples e transparentes a partir dos números informados; amostras pequenas são sinalizadas em vez de disfarçadas de precisão. Pare e procure cuidado profissional se sentir dor.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).

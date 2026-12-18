![demo](assets/demo.gif)

# ara1728 · Beach Volleyball Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![logo](assets/logo.svg)

> Dos jugadores, un cuaderno: viento, sol y matemática del side-out.

Cuaderno local para parejas de vóley playa: ajustes de viento y sol, objetivos de saque y división defensiva desde tus números de side-out y ataque.

## Qué hace

- Ajustes de viento y sol para lanzamiento y objetivo del saque
- Valor esperado del rally desde side-out y eficiencia de ataque
- División defensiva y señales de mano por perfil rival

- Trilingual interface (EN / PT / ES) with a visible selector, saved preference and English by default.
- Dark premium dashboard — sand court pairs — accent `#22d3ee`.
- Go, standard library only, zero dependencies, fully offline.

## Ejemplo real de la demo

Entrada de ejemplo (`exemplo/partida.json`):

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

Salida de la demo (sin conexión, datos ficticios fijos):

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

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```sh
make check
```

Las pruebas trilingües verifican que los diccionarios EN/PT/ES comparten las mismas claves, que el selector de idioma persiste en localStorage y que los tres README se enlazan. `make check` también compara el gráfico determinista con diff.

## Privacidad

Todo se ejecuta en tu máquina. El servidor escucha solo en `127.0.0.1:17280`, usa solo la biblioteca estándar, tiene cero dependencias, sin cuenta, sin nube y sin telemetría. Tus datos nunca salen de la computadora.

## Límites honestos

Es un apoyo de planificación, no es consejo médico ni sustituye a un entrenador cualificado, al arbitraje o a las reglas oficiales de competición. Las estimaciones son heurísticas simples y transparentes desde los números ingresados; las muestras pequeñas se señalan en vez de disfrazarse de precisión. Detente y busca atención profesional si sientes dolor.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).

<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1104" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1104" width="120"></p>

# ARA 1104 — Plan de Sueño Saludable

**Sube una escalera del lavanda al cian: la hora de dormir y de despertar avanzan unos minutos cada semana hasta tu horario objetivo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1104/actions/workflows/ci.yml/badge.svg)

> ARA 1104 · Plano de Sono Saudável — monta planos graduais para sono saudável (família ARA 11xx)

## Qué hace

ARA 1104 crea un plan semanal gradual desde tu hora actual de dormir/despertar hasta tu hora objetivo. Cada semana ambos relojes avanzan como máximo el ritmo elegido (5–60 min/semana), con tope en el paso final, así dormir y despertar pueden llegar en semanas distintas cuando sus desplazamientos difieren. Los desplazamientos siguen el camino más corto en el reloj de 24 h y cruzan la medianoche correctamente (01:30 → 23:00 es −150 min, no +1290).

- Interfaz de escalera semanal (peldaños lavanda → cian) con fechas, horarios de dormir/despertar, duración de la ventana de sueño y progreso por semana
- Hitos: inicio, mitad del camino, objetivo de dormir, objetivo de despertar, plan completo
- Notas aritméticas (desplazamiento grande, ritmo rápido, ventana declarada menor de 7 h o mayor de 9 h 30) — nunca un diagnóstico
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1104](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1104 demo
./bin/ara1104 demo --lang es
./bin/ara1104 plan exemplo/plano.json
./bin/ara1104 grafico assets/grafico.svg
./bin/ara1104 serve   # http://127.0.0.1:11040
make check
```

## Demo determinista

```text
ARA 1104 — Plan de Sueño Saludable (demo, 2026-12-17)
01:30 → 23:00 bedtime · 09:00 → 06:30 wake · 15 min/week · 10 weeks · 2026-12-21 … 2027-02-28
- semana  1  2026-12-21  bed 01:15  wake 08:45  7h30   10%
- semana  5  2027-01-18  bed 00:15  wake 07:45  7h30   50%
- semana 10  2027-02-22  bed 23:00  wake 06:30  7h30  100%
Aritmética solo sobre la ventana de sueño declarada — no es consejo médico ni diagnóstico.
```

## Ejemplo de entrada

Mira [`exemplo/plano.json`](exemplo/plano.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```json
{
  "current_bedtime": "01:30",
  "current_wake": "09:00",
  "target_bedtime": "23:00",
  "target_wake": "06:30",
  "pace_min_per_week": 15,
  "start_date": "2026-12-21"
}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1104","porta":11040}` |
| GET | `/api/demo` | plan de demostración determinista |
| POST | `/api/plan` | crea un plan desde el JSON anterior |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren duraciones que cruzan la medianoche, desplazamientos por el camino más corto, llegada en semanas distintas, hitos, avisos, entrada no válida, la API y la UI/READMEs trilingües (mismas claves i18n en EN/PT/ES).

## Privacidad

Funciona solo en `127.0.0.1:11040`, sin conexión, sin telemetría, sin CDN y sin nube. Tu horario nunca sale de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esta herramienta solo hace aritmética sobre la ventana de sueño que **tú declaras**. No mide tu sueño real, no diagnostica trastornos del sueño y **no** sustituye a un profesional de la salud. Las notas que muestra (duración de la ventana, ritmo, tamaño del desplazamiento) son aritmética simple, no consejo médico. Si tienes problemas persistentes de sueño, ronquidos con pausas respiratorias o somnolencia diurna excesiva, busca atención médica.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).

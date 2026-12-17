<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1104" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1104" width="120"></p>

# ARA 1104 — Plano de Sono Saudável

**Suba uma escada do lavanda ao ciano: hora de dormir e de acordar avançam alguns minutos por semana até o horário-alvo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1104/actions/workflows/ci.yml/badge.svg)

> ARA 1104 · Plano de Sono Saudável — monta planos graduais para sono saudável (família ARA 11xx)

## O que faz

O ARA 1104 monta um plano semanal gradual da sua hora atual de dormir/acordar até a hora-alvo. A cada semana os dois relógios avançam no máximo o ritmo escolhido (5–60 min/semana), com trava no degrau final, então dormir e acordar podem chegar em semanas diferentes quando os deslocamentos diferem. Os deslocamentos seguem o caminho mais curto no relógio de 24h e atravessam a meia-noite corretamente (01:30 → 23:00 é −150 min, não +1290).

- Interface em escada semanal (degraus lavanda → ciano) com datas, horários de dormir/acordar, duração da janela de sono e progresso por semana
- Marcos: início, metade do caminho, alvo de dormir, alvo de acordar, plano completo
- Notas aritméticas (deslocamento grande, ritmo rápido, janela declarada abaixo de 7h ou acima de 9h30) — nunca um diagnóstico
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1104](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1104 demo
./bin/ara1104 demo --lang pt
./bin/ara1104 plan exemplo/plano.json
./bin/ara1104 grafico assets/grafico.svg
./bin/ara1104 serve   # http://127.0.0.1:11040
make check
```

## Demo determinística

```text
ARA 1104 — Plano de Sono Saudável (demo, 2026-12-17)
01:30 → 23:00 bedtime · 09:00 → 06:30 wake · 15 min/week · 10 weeks · 2026-12-21 … 2027-02-28
- semana  1  2026-12-21  bed 01:15  wake 08:45  7h30   10%
- semana  5  2027-01-18  bed 00:15  wake 07:45  7h30   50%
- semana 10  2027-02-22  bed 23:00  wake 06:30  7h30  100%
Aritmética apenas sobre a janela de sono declarada — não é orientação médica nem diagnóstico.
```

## Exemplo de entrada

Veja [`exemplo/plano.json`](exemplo/plano.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline:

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

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1104","porta":11040}` |
| GET | `/api/demo` | plano de demonstração determinístico |
| POST | `/api/plan` | monta um plano a partir do JSON acima |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem durações que atravessam a meia-noite, deslocamentos pelo caminho mais curto, chegada em semanas diferentes, marcos, avisos, entrada inválida, a API e a UI/READMEs trilíngues (mesmas chaves i18n em EN/PT/ES).

## Privacidade

Roda só em `127.0.0.1:11040`, offline, sem telemetria, sem CDN e sem nuvem. Seu horário nunca sai da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Esta ferramenta só faz aritmética sobre a janela de sono que **você declara**. Ela não mede seu sono de verdade, não diagnostica distúrbios do sono e **não** substitui um profissional de saúde. As notas exibidas (duração da janela, ritmo, tamanho do deslocamento) são aritmética simples, não orientação médica. Se você tem problemas persistentes de sono, ronco com pausas na respiração ou sonolência excessiva durante o dia, procure atendimento médico.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).

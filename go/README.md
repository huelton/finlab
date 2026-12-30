# go/

Quartas: Go — workers, filas, CLI, concorrência.

## Entregáveis

- `relatorio-diario/` — Semana 2: worker que consome eventos de
  lançamento de uma fila (memória ou Redis via RESP na stdlib), agrega
  por dia/categoria com idempotência por `id` e imprime o fechamento
  diário em Markdown. Decisão no ADR 003.

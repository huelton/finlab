# ADR 003 — Worker Go com fila abstraída e Redis via RESP na stdlib

Data: 30/12/2026 · Status: aceito (aguardando revisão no PR)

## Contexto

O relatório diário da Semana 2 precisa consumir os lançamentos que a API
Java publica, sem acoplar os dois lados. Opções de transporte: chamada
síncrona API→worker, fila em Redis (lista), ou broker dedicado
(Kafka/RabbitMQ). E, escolhido o Redis, cliente via biblioteca
(go-redis) ou protocolo direto.

## Decisão

Fila em lista do Redis (`RPUSH` na publicação, `BLPOP` no consumo),
atrás de uma interface `Fila` com dois adaptadores: `FilaMemoria`
(padrão, zero dependência) e `FilaRedis`, que fala o protocolo RESP
usando só a stdlib (`net` + `bufio`). Valores em centavos (`int64`) e
idempotência pelo `id` do evento, porque a entrega é *at-least-once*.

## Consequências

- O módulo roda e testa em qualquer máquina, sem Redis e sem rede — os
  testes do adaptador Redis usam um servidor fake via `net.Pipe` e
  verificam o protocolo, não um servidor real.
- Zero dependência externa: `go.mod` vazio de requires, build auditável.
  Custo: sem pool, retry, TLS nem cluster — aceitável aqui, errado em
  produção, onde a lib oficial é a escolha.
- Redis-lista não tem ack: evento consumido sai da fila antes de o
  relatório existir. Se o worker cair no meio, perde o fechamento.
  Mitigação futura: `BRPOPLPUSH` para lista de processamento ou
  agregação persistida; Kafka só se o volume/replay justificar.
- Trocar o transporte depois (SQS, Kafka) é um adaptador novo da
  interface `Fila`, sem tocar em `Agregador` nem no relatório.

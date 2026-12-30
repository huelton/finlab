# Worker de relatório diário (Go)

Semana 2 do finlab, entregável de quarta: um worker em Go que consome
eventos de lançamento de uma fila, agrega por dia/categoria e imprime o
fechamento do dia em Markdown. É a peça que, na arquitetura da semana,
recebe os lançamentos publicados pela API Java sem acoplar os dois lados:
a API publica e segue a vida; o relatório nasce de forma assíncrona.

```mermaid
flowchart LR
    API[API Java<br/>contas e lançamentos] -->|RPUSH evento JSON| Redis[(Redis<br/>lista finlab:lancamentos)]
    Redis -->|BLPOP| Worker[Worker Go<br/>este módulo]
    Worker --> Relatorio[Relatório diário<br/>Markdown por categoria]
    Demo[Fila em memória<br/>modo demo] -.-> Worker
```

## Como rodar (3 comandos)

```bash
cd go/relatorio-diario
go test ./...        # 8 testes, sem Redis e sem rede
go run .             # modo demo: fila em memória com eventos fictícios
```

Com Redis de verdade (a partir da raiz do repo):

```bash
docker compose up -d redis
cd go/relatorio-diario
go run . -modo redis -publicar-demo   # publica a demo e consome
```

Flags: `-dia AAAA-MM-DD` (padrão: hoje), `-redis host:porta` (ou
`REDIS_ADDR`), `-fila chave` (padrão `finlab:lancamentos`).

## Contrato do evento

```json
{"id":"demo-2","data":"2026-12-30","descricao":"Supermercado","categoria":"mercado","valor_centavos":-42317}
```

- `valor_centavos` é `int64`: dinheiro nunca é float. Positivo = receita,
  negativo = despesa.
- `id` é a chave de idempotência: fila entrega *pelo menos uma vez*, então
  reentrega do mesmo `id` é ignorada e contada no relatório.
- Payload inválido não derruba o worker: é contado como inválido (em
  produção iria para uma dead-letter queue com o payload original).

A demo inclui de propósito um duplicado e um payload quebrado para isso
ficar visível na saída.

## Decisões e trade-offs

- **Interface `Fila`, dois adaptadores** (memória e Redis), mesmo padrão do
  `Embedder` do ADR 002: o caminho principal roda e testa sem infra; o
  Redis entra sem tocar na lógica de agregação. Ver ADR 003.
- **RESP na stdlib, sem go-redis**: `BLPOP`/`RPUSH` são dois comandos; o
  cliente manual tem ~120 linhas e zero dependência. Em produção eu usaria
  a lib oficial (pool, retry, TLS, cluster) — aqui o objetivo é mostrar o
  protocolo e manter o módulo auditável de ponta a ponta.
- **Worker one-shot**: consome até a fila esvaziar (timeout do `BLPOP`) e
  imprime. É o formato de um fechamento diário agendado (cron). Um worker
  contínuo trocaria o sinal de parada por loop com backoff e shutdown
  gracioso via `context` — a interface já recebe `ctx` para isso.
- **Agregação em memória**: o estado vive no processo. Se cair no meio, o
  relatório se perde (mas os eventos já consumidos também saíram da fila).
  Produção pediria ack manual (ex.: `BRPOPLPUSH` para lista de
  processamento) ou agregação persistida — anotado como próximo passo,
  não escondido.

## O que faria diferente em produção

Dead-letter queue para inválidos, métricas (consumidos/duplicados/DLQ),
log estruturado, retry com backoff na conexão, e o relatório gravado
(S3/banco) em vez de impresso — com o mesmo `Agregador`, só muda a borda.

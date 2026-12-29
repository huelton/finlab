# Busca semântica de lançamentos (Python + IA)

Entregável de terça 29/12/2026 — Semana 2 do roteiro `finlab`.

## Problema

Buscar no extrato por palavra exata falha: quem procura "comida" quer
mercado, restaurante e padaria, mesmo sem a palavra "comida" em nenhuma
descrição. Embeddings resolvem isso: cada descrição vira um vetor e a
busca ranqueia por similaridade de cosseno com a consulta.

## Como rodar (3 comandos, sem instalar nada)

```bash
cd python-ia/busca-semantica
python3 busca.py "supermercado"                 # baseline local, sem chave
python3 -m unittest discover -s tests -v   # testes
```

Com embeddings reais do Gemini (chave só no ambiente, nunca no repo):

```bash
GEMINI_API_KEY=<sua-chave> python3 busca.py "comida"
```

## Arquitetura

```mermaid
flowchart LR
    C[consulta] --> E{Embedder}
    L[descrições dos lançamentos] --> E
    E -->|sem chave| H[HashingEmbedder<br/>baseline local]
    E -->|com GEMINI_API_KEY| G[GeminiEmbedder<br/>text-embedding-004]
    H --> S[similaridade de cosseno]
    G --> S
    S --> R[top N ranqueado]
```

## Decisões e trade-offs

- **Interface `Embedder` com dois adaptadores** (ADR 002): o baseline local
  roda em qualquer lugar, sem custo nem chave, e é a régua para medir o
  ganho dos embeddings reais. Sem baseline, "funciona" vira opinião.
- **Sem dependências**: só stdlib (`urllib` em vez de SDK). Para um script
  de portfólio, zero `pip install` vale mais que conveniência.
- **Dados de exemplo fictícios** até a API Java (Semana 2) servir
  lançamentos reais; a função `buscar()` já recebe a lista por parâmetro.

## O que faria diferente em produção

- Embeddings pré-computados e indexados (pgvector no PostgreSQL que já
  está no docker-compose, ou Qdrant na Semana 3), não recalculados a cada
  consulta.
- Cache por descrição normalizada e batch na API de embeddings.
- Avaliação com conjunto rotulado de consultas (precisão@5) antes de
  trocar de modelo — entra no entregável de evals da Semana 3.

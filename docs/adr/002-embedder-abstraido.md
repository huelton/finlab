# ADR 002 — Embedder abstraído com baseline local

Data: 29/12/2026 · Status: aceito (aguardando revisão no PR)

## Contexto

A busca semântica de lançamentos precisa de embeddings. As opções:
API externa (Gemini), modelo local pesado (sentence-transformers) ou
baseline simples sem ML (bag-of-words com hashing).

## Decisão

Interface `Embedder` com dois adaptadores: `HashingEmbedder` (local,
determinístico, zero dependência) como padrão e `GeminiEmbedder`
(REST via stdlib) quando `GEMINI_API_KEY` existe no ambiente.

## Consequências

- O projeto roda e testa em qualquer máquina, sem chave nem custo —
  importante para CI e para quem clona o portfólio.
- O baseline vira régua: o ganho do embedding real é mensurável
  (ex.: "comida" com score 0 no baseline, match real com Gemini).
- Custo: duas implementações para manter e o baseline pode induzir
  falsa sensação de "busca pronta" — mitigado documentando a limitação
  no README e num teste que a expõe.
- Trocar de provedor/modelo depois é um adaptador novo, sem tocar
  na lógica de busca.

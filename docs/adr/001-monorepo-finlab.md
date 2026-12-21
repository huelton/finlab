# ADR 001 — Monorepo `finlab` com pastas por stack

- **Status:** aceita
- **Data:** 2026-12-19

## Contexto

O portfólio cobre Java, Python/IA, Go e front-end num ritmo de um entregável
por dia. Repositórios separados por projeto tendem a virar coleção de começos
abandonados e diluem o histórico de commits.

## Decisão

Um único repositório `finlab`, com pastas por stack e um projeto fechado por
semana. Um projeto só ganha repositório próprio quando merecer vitrine isolada.

## Alternativas consideradas

- Um repo por projeto — histórico fragmentado, manutenção de CI repetida.
- Um repo por stack — perde a história do projeto da semana, que cruza stacks.

## Consequências

Histórico único e legível; CI compartilhado. Em troca, é preciso disciplina de
pastas e README por projeto para o repo não virar gaveta.

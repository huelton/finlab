# ADR 004 — Dashboard Next.js com dados mock atrás do contrato em centavos

- **Status:** aceita
- **Data:** 2026-12-31

## Contexto

Quinta da Semana 2 pede o dashboard (saldo, gráfico por categoria, busca
semântica), mas a API Java de contas e lançamentos ainda não existe. O
front não pode esperar a API para nascer, nem inventar um contrato que a
API depois tenha que imitar. Terça e quarta já fixaram contratos: o
evento do worker Go (`id`, `data`, `descricao`, `categoria`,
`valor_centavos` inteiro) e a busca por similaridade de cosseno com
baseline local sem chave (ADR 002).

## Decisão

Next.js (App Router) em `frontend/dashboard/`, com três separações:

1. **Fonte atrás de função async** — `listarLancamentos()` devolve mock
   hoje e vira `fetch` na API Java depois, sem tocar página nem testes.
   O mock usa o mesmo contrato em centavos do worker Go.
2. **Lógica em funções puras** (`lib/resumo.js`, `lib/busca.js`), sem
   React: testáveis com `node:test`, sem framework de teste.
3. **Server Component por padrão** — resumo e gráfico chegam em HTML
   pronto; só a busca é componente cliente, rodando o baseline hashing
   no navegador, sem chave e sem rede.

## Alternativas consideradas

- Esperar a API Java — atrasa o front uma semana e perde a integração
  dos contratos enquanto eles ainda são baratos de ajustar.
- Chamar a API de embeddings do Gemini direto do navegador — exigiria
  expor a chave no cliente. Inaceitável; embedding real é do servidor.
- SPA Vite + React — funciona, mas o roteiro prevê Next (deploy e
  landing na Semana 4) e Server Components reduzem o JS enviado.
- Biblioteca de gráficos/CSS — peso e superfície de revisão sem ganho
  para 7 categorias; barra proporcional em CSS resolve.

## Consequências

- A página já demonstra a Semana 2 inteira (contratos de terça e quarta
  visíveis numa tela) e a troca mock → API fica localizada numa função.
- A busca no navegador é baseline honesto (palavra em comum), rotulada
  como tal na tela; o ranking com embeddings reais entra via servidor.
- Dependências mínimas e versões fixadas (next/react/react-dom);
  `package-lock.json` versionado para build reproduzível.
- Revisar quando a API Java existir: estados de carregamento/erro,
  autenticação e cache passam a ser decisões reais do front.

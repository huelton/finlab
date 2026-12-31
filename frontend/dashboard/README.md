# Dashboard — saldo, categorias e busca semântica (Semana 2, front-end)

A cara da Semana 2 do `finlab`: uma página Next.js que mostra o resumo
do mês (saldo, receitas, despesas), o gráfico de despesas por categoria
e uma busca semântica sobre os lançamentos — reaproveitando os contratos
dos entregáveis de terça (busca semântica em Python) e quarta (worker Go).

## Como rodar

```bash
cd frontend/dashboard
npm install
npm run dev     # http://localhost:3000
npm test        # 6 testes das funções puras (node:test, sem framework)
```

## Como está montado

```mermaid
flowchart LR
    A[listarLancamentos<br/>mock hoje, API Java depois] --> B[lib/resumo.js<br/>saldo e categorias]
    A --> C[app/page.jsx<br/>Server Component]
    B --> C
    C --> D[HTML pronto]
    A --> E[components/BuscaSemantica.jsx<br/>único cliente]
    F[lib/busca.js<br/>hashing + cosseno] --> E
```

- **Contrato em centavos**: `valorCentavos` inteiro, positivo = receita —
  o mesmo do evento JSON que o worker Go consome. Formatação BRL só na
  exibição (`Intl.NumberFormat`).
- **Fonte atrás de função async**: `listarLancamentos()` devolve mock com
  os mesmos dados fictícios da busca em Python. Quando a API Java servir
  lançamentos reais, só essa função vira `fetch`; página e testes não mudam.
- **Busca baseline no navegador**: hashing + similaridade de cosseno, sem
  chave e sem rede — acha por palavra em comum, não por significado.
  Embedding de verdade (Gemini) roda no servidor, porque chave de API
  nunca vai para o browser; o front consumirá o ranking pronto.
- **Sem framework de CSS/gráfico**: barras são `div` com largura
  proporcional. O entregável é o dashboard, não um design system.

## Decisão e trade-offs

Ver `docs/adr/004-dashboard-nextjs-dados-mock.md`. Resumo: Next.js App
Router com Server Component para o resumo (HTML pronto, JS só na busca),
dependências mínimas (next/react/react-dom, versões fixadas) e lógica em
funções puras testáveis sem subir a página.

## O que faria diferente em produção

- Dados reais via API Java com autenticação (Semana 4, JWT) e estados de
  carregamento/erro; hoje a fonte mock nunca falha.
- Busca semântica no servidor com embeddings reais e score calibrado,
  mantendo este baseline como fallback offline.
- Gráfico com biblioteca acessível (tooltip, legenda) quando houver
  séries temporais; para 7 categorias, barra CSS basta.
- Testes de componente (Testing Library) além dos testes de lógica.

# finlab

Portfólio público de engenharia de software e IA aplicada ao domínio financeiro,
construído em entregáveis pequenos e fechados: um por dia útil, um projeto por semana.

## Por que financeiro

13+ anos de backend bancário viram vantagem aqui: contas, lançamentos, Pix, faturas,
conciliação e relatórios são problemas que eu conheço por dentro — e cada projeto
responde a uma pergunta real de entrevista de arquiteto ou de cliente freelance.

## Stacks e rotação

| Dia | Pasta | Foco |
|---|---|---|
| Seg | `java/` | Java / Spring Boot: API, DDD, hexagonal, eventos |
| Ter | `python-ia/` | Python + IA: LLM, RAG, agentes (rota 80/20) |
| Qua | `go/` | Go: workers, filas, CLI, performance |
| Qui | `frontend/` | React/Next: a cara do projeto da semana |
| Sex | integração | Conecta as peças: agente, MCP, evals |
| Sáb | fechamento | README, demo, tag `vX.Y` |

## Padrão de qualidade

Todo projeto da semana fecha com: README (problema, como rodar em 3 comandos,
diagrama, trade-offs), ADR das decisões relevantes em `docs/adr/`, testes do
caminho principal com CI, Docker Compose e demo. Sem segredo no repositório:
`.env.example` sim, chave real nunca.

## Projetos

- Semana 1 (21–27/12/2026): fundação — chatbot Gemini, CLI Go de extrato CSV,
  página de transações, classificação de transações com LLM.
- Semana 2: API Java de contas e lançamentos + busca semântica + dashboard.
- Semana 3: RAG financeiro com citações e evals.
- Semana 4: produto no ar — JWT, agente LangGraph, MCP, deploy.

## Como rodar

Cada pasta de stack traz seu próprio README com os comandos. Na raiz:

```bash
cp .env.example .env   # preencha suas chaves locais
docker compose up      # sobe os serviços da semana atual
```

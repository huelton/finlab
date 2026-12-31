// Dashboard da Semana 2 (quinta, front-end): saldo, gráfico de despesas
// por categoria e busca semântica sobre os lançamentos.
//
// Server Component: lê a fonte (mock hoje, API Java depois), agrega com
// as funções puras de lib/ e entrega HTML pronto. Só a busca é cliente.

import BuscaSemantica from "../components/BuscaSemantica.jsx";
import { listarLancamentos } from "../lib/lancamentos.js";
import { resumir, despesasPorCategoria, formatarBRL } from "../lib/resumo.js";

export default async function Pagina() {
  const lancamentos = await listarLancamentos();
  const resumo = resumir(lancamentos);
  const categorias = despesasPorCategoria(lancamentos);
  const maiorFrac = categorias[0]?.fracao ?? 1;

  return (
    <main>
      <header>
        <h1>finlab · dashboard</h1>
        <p className="nota">
          Lançamentos de dezembro/2026 (dados fictícios até a API Java
          servir os reais). Valores em centavos no contrato, formatados
          só na exibição.
        </p>
      </header>

      <section className="cartoes" aria-label="Resumo do mês">
        <article>
          <h2>Saldo</h2>
          <strong>{formatarBRL(resumo.saldoCentavos)}</strong>
        </article>
        <article>
          <h2>Receitas</h2>
          <strong className="receita">{formatarBRL(resumo.receitasCentavos)}</strong>
        </article>
        <article>
          <h2>Despesas</h2>
          <strong className="despesa">{formatarBRL(resumo.despesasCentavos)}</strong>
        </article>
      </section>

      <section aria-labelledby="categorias-titulo">
        <h2 id="categorias-titulo">Despesas por categoria</h2>
        <ul className="categorias">
          {categorias.map(({ categoria, totalCentavos, fracao }) => (
            <li key={categoria}>
              <span className="categoria-nome">{categoria}</span>
              <span className="barra" aria-hidden="true">
                <span style={{ width: `${(fracao / maiorFrac) * 100}%` }} />
              </span>
              <span className="categoria-valor">
                {formatarBRL(totalCentavos)} ({(fracao * 100).toFixed(1).replace(".", ",")}%)
              </span>
            </li>
          ))}
        </ul>
      </section>

      <BuscaSemantica lancamentos={lancamentos} />

      <section aria-labelledby="lancamentos-titulo">
        <h2 id="lancamentos-titulo">Lançamentos</h2>
        <ul className="lancamentos">
          {lancamentos.map((l) => (
            <li key={l.id}>
              <span>
                {l.descricao}
                <small>
                  {l.data.split("-").reverse().join("/")} · {l.categoria}
                </small>
              </span>
              <strong className={l.valorCentavos < 0 ? "despesa" : "receita"}>
                {formatarBRL(l.valorCentavos)}
              </strong>
            </li>
          ))}
        </ul>
      </section>
    </main>
  );
}

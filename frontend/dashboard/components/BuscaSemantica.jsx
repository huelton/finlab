"use client";

// Único componente cliente da página: a busca roda no navegador sobre os
// lançamentos já carregados. Baseline local (lib/busca.js) — embedding
// de verdade é trabalho do servidor, chave nunca vai para o browser.

import { useMemo, useState } from "react";
import { buscar } from "../lib/busca.js";
import { formatarBRL } from "../lib/resumo.js";

export default function BuscaSemantica({ lancamentos }) {
  const [consulta, setConsulta] = useState("");
  const resultados = useMemo(
    () => (consulta.trim() ? buscar(consulta, lancamentos) : []),
    [consulta, lancamentos],
  );

  return (
    <section aria-labelledby="busca-titulo">
      <h2 id="busca-titulo">Busca semântica</h2>
      <p className="nota">
        Baseline local por similaridade de cosseno (sem chave, sem rede):
        acha por palavra em comum. Tente “supermercado” ou “assinatura”.
      </p>
      <input
        type="search"
        value={consulta}
        onChange={(e) => setConsulta(e.target.value)}
        placeholder="O que você procura nos lançamentos?"
        aria-label="Buscar lançamentos"
      />
      {consulta.trim() && resultados.length === 0 && (
        <p className="nota">Nenhum lançamento parecido com “{consulta}”.</p>
      )}
      <ul className="lancamentos">
        {resultados.map(({ lancamento, score }) => (
          <li key={lancamento.id}>
            <span>
              {lancamento.descricao}
              <small>
                {lancamento.categoria} · similaridade {score.toFixed(3)}
              </small>
            </span>
            <strong className={lancamento.valorCentavos < 0 ? "despesa" : "receita"}>
              {formatarBRL(lancamento.valorCentavos)}
            </strong>
          </li>
        ))}
      </ul>
    </section>
  );
}

import { test } from "node:test";
import assert from "node:assert/strict";

import { listarLancamentos } from "./lancamentos.js";
import { resumir, despesasPorCategoria, formatarBRL } from "./resumo.js";

test("resumo do mock: saldo = receitas + despesas, em centavos", async () => {
  const resumo = resumir(await listarLancamentos());
  assert.equal(resumo.receitasCentavos, 1500000);
  assert.equal(resumo.despesasCentavos, -125632);
  assert.equal(resumo.saldoCentavos, 1374368);
  assert.equal(resumo.quantidade, 10);
});

test("despesas por categoria: maior primeiro, frações somam 1", async () => {
  const categorias = despesasPorCategoria(await listarLancamentos());
  assert.equal(categorias[0].categoria, "mercado");
  assert.equal(categorias[0].totalCentavos, -34210);
  const somaFracoes = categorias.reduce((s, c) => s + c.fracao, 0);
  assert.ok(Math.abs(somaFracoes - 1) < 1e-9);
  assert.ok(categorias.every((c) => c.categoria !== "receita"));
});

test("formatarBRL: centavos viram moeda pt-BR", () => {
  // Intl usa espaço não separável após R$; normaliza para comparar.
  const normalizarEspacos = (s) => s.replace(/\s/g, " ");
  assert.equal(normalizarEspacos(formatarBRL(1374368)), "R$ 13.743,68");
  assert.equal(normalizarEspacos(formatarBRL(-34210)), "-R$ 342,10");
  assert.equal(normalizarEspacos(formatarBRL(0)), "R$ 0,00");
});

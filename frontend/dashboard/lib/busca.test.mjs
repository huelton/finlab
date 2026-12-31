import { test } from "node:test";
import assert from "node:assert/strict";

import { listarLancamentos } from "./lancamentos.js";
import { buscar, normalizar } from "./busca.js";

test("busca encontra por palavra em comum, ignorando acento e caixa", async () => {
  const lancamentos = await listarLancamentos();
  const resultados = buscar("SUPERMERCADO", lancamentos);
  assert.equal(resultados[0].lancamento.descricao, "Supermercado Pão de Açúcar");
  assert.ok(resultados[0].score > 0);
});

test("busca sem palavra em comum retorna vazio, não ranking inventado", async () => {
  const lancamentos = await listarLancamentos();
  assert.deepEqual(buscar("criptomoeda", lancamentos), []);
  assert.deepEqual(buscar("", lancamentos), []);
});

test("normalizar remove acento e pontuação", () => {
  assert.deepEqual(normalizar("Pão de Açúcar!"), ["pao", "de", "acucar"]);
});

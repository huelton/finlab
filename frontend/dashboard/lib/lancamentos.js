// Fonte de lançamentos do dashboard (Semana 2, front-end).
//
// O contrato é o mesmo do evento que o worker Go consome
// (go/relatorio-diario): id, data AAAA-MM-DD, descricao, categoria e
// valorCentavos inteiro (positivo = receita, negativo = despesa).
// Dinheiro nunca é float — nem no front.
//
// Hoje a fonte é mock, com os mesmos dados fictícios da busca semântica
// em Python. Quando a API Java servir lançamentos reais, só esta função
// muda (fetch na API); página, resumo e busca não sabem de onde veio.

const LANCAMENTOS_MOCK = [
  { id: "l01", data: "2026-12-05", descricao: "Salário mensal PJ", categoria: "receita", valorCentavos: 1500000 },
  { id: "l02", data: "2026-12-06", descricao: "Supermercado Pão de Açúcar", categoria: "mercado", valorCentavos: -34210 },
  { id: "l03", data: "2026-12-07", descricao: "Conta de luz Enel", categoria: "moradia", valorCentavos: -21467 },
  { id: "l04", data: "2026-12-08", descricao: "Netflix assinatura mensal", categoria: "assinaturas", valorCentavos: -3990 },
  { id: "l05", data: "2026-12-10", descricao: "Uber corrida centro", categoria: "transporte", valorCentavos: -3150 },
  { id: "l06", data: "2026-12-12", descricao: "Farmácia Drogasil", categoria: "saúde", valorCentavos: -8735 },
  { id: "l07", data: "2026-12-14", descricao: "Restaurante japonês delivery", categoria: "alimentação", valorCentavos: -12890 },
  { id: "l08", data: "2026-12-16", descricao: "Posto Shell combustível", categoria: "transporte", valorCentavos: -25000 },
  { id: "l09", data: "2026-12-18", descricao: "Padaria café da manhã", categoria: "alimentação", valorCentavos: -4200 },
  { id: "l10", data: "2026-12-20", descricao: "Academia mensalidade", categoria: "saúde", valorCentavos: -11990 },
];

// Async de propósito: a assinatura já é a de uma chamada de API, então a
// troca mock -> HTTP não muda quem consome.
export async function listarLancamentos() {
  return [...LANCAMENTOS_MOCK].sort((a, b) => b.data.localeCompare(a.data));
}

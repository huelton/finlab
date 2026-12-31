// Agregações do dashboard: funções puras sobre lançamentos em centavos.
// Sem React aqui — é o que os testes cobrem e o que sobrevive à troca
// da fonte mock pela API Java.

export function resumir(lancamentos) {
  let receitasCentavos = 0;
  let despesasCentavos = 0;
  for (const l of lancamentos) {
    if (l.valorCentavos > 0) receitasCentavos += l.valorCentavos;
    else despesasCentavos += l.valorCentavos;
  }
  return {
    receitasCentavos,
    despesasCentavos,
    saldoCentavos: receitasCentavos + despesasCentavos,
    quantidade: lancamentos.length,
  };
}

// Despesas por categoria, maior primeiro, com a fração do total de
// despesas (0..1) para a largura da barra do gráfico.
export function despesasPorCategoria(lancamentos) {
  const porCategoria = new Map();
  let totalDespesas = 0;
  for (const l of lancamentos) {
    if (l.valorCentavos >= 0) continue;
    porCategoria.set(l.categoria, (porCategoria.get(l.categoria) ?? 0) + l.valorCentavos);
    totalDespesas += l.valorCentavos;
  }
  return [...porCategoria.entries()]
    .map(([categoria, totalCentavos]) => ({
      categoria,
      totalCentavos,
      fracao: totalDespesas === 0 ? 0 : totalCentavos / totalDespesas,
    }))
    .sort((a, b) => a.totalCentavos - b.totalCentavos);
}

const formatoBRL = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

// -123456 -> "-R$ 1.234,56" (mesmo contrato do FormatarBRL do worker Go).
export function formatarBRL(centavos) {
  return formatoBRL.format(centavos / 100);
}

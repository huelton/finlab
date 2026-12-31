// Busca semântica no navegador: baseline local, sem chave e sem rede.
//
// É o mesmo desenho do entregável de terça (python-ia/busca-semantica,
// ADR 002): cada token vira uma posição num vetor de dimensão fixa
// (hashing) e o ranking é por similaridade de cosseno. Acha por palavra
// em comum, não por significado — "comida" não encontra "restaurante".
//
// Por que não chamar o Gemini daqui? Chave de API nunca vai para o
// navegador. Embedding de verdade roda no servidor (serviço Python da
// terça, atrás da API) e o front só consome o ranking. Até lá, este
// baseline mantém a tela honesta e demonstrável offline.

const DIMENSAO = 256;

export function normalizar(texto) {
  return texto
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .match(/[a-z0-9]+/g) ?? [];
}

// FNV-1a: hash simples e determinístico (o Python usa MD5; o baseline
// não precisa coincidir entre linguagens, o contrato é a interface).
function hashToken(token) {
  let hash = 0x811c9dc5;
  for (let i = 0; i < token.length; i++) {
    hash ^= token.charCodeAt(i);
    hash = Math.imul(hash, 0x01000193);
  }
  return (hash >>> 0) % DIMENSAO;
}

export function vetor(texto) {
  const v = new Array(DIMENSAO).fill(0);
  for (const token of normalizar(texto)) v[hashToken(token)] += 1;
  return v;
}

export function similaridadeCosseno(a, b) {
  let produto = 0;
  let normaA = 0;
  let normaB = 0;
  for (let i = 0; i < a.length; i++) {
    produto += a[i] * b[i];
    normaA += a[i] * a[i];
    normaB += b[i] * b[i];
  }
  if (normaA === 0 || normaB === 0) return 0;
  return produto / (Math.sqrt(normaA) * Math.sqrt(normaB));
}

// Retorna os `top` lançamentos mais similares à consulta, com score.
// Score 0 (nenhuma palavra em comum) fica fora: tela vazia honesta
// vale mais que ranking inventado.
export function buscar(consulta, lancamentos, top = 5) {
  const vetorConsulta = vetor(consulta);
  return lancamentos
    .map((lancamento) => ({
      lancamento,
      score: similaridadeCosseno(vetorConsulta, vetor(lancamento.descricao)),
    }))
    .filter((r) => r.score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, top);
}

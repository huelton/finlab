"""Busca semântica de lançamentos: ranqueia descrições por similaridade.

Uso:
    python3 busca.py "supermercado"          # top 5 lançamentos mais parecidos
    python3 busca.py "uber" --top 3
    GEMINI_API_KEY=... python3 busca.py "comida"   # embeddings reais

Sem chave, usa o baseline local (HashingEmbedder): acha por palavra em
comum, não por significado. Com Gemini, "comida" encontra "restaurante"
e "mercado" mesmo sem palavra igual — é essa a diferença que o entregável
quer demonstrar e medir.
"""

from __future__ import annotations

import argparse
import sys
from dataclasses import dataclass

from embeddings import Embedder, embedder_padrao, similaridade_cosseno


@dataclass(frozen=True)
class Lancamento:
    descricao: str
    categoria: str
    valor: float  # negativo = despesa


# Dados de exemplo (fictícios) até a API Java da Semana 2 servir lançamentos reais.
LANCAMENTOS_EXEMPLO = [
    Lancamento("Supermercado Pão de Açúcar", "mercado", -342.10),
    Lancamento("Restaurante japonês delivery", "alimentação", -128.90),
    Lancamento("Uber corrida centro", "transporte", -31.50),
    Lancamento("Posto Shell combustível", "transporte", -250.00),
    Lancamento("Netflix assinatura mensal", "assinaturas", -39.90),
    Lancamento("Farmácia Drogasil", "saúde", -87.35),
    Lancamento("Conta de luz Enel", "moradia", -214.67),
    Lancamento("Salário mensal PJ", "receita", 15000.00),
    Lancamento("Padaria café da manhã", "alimentação", -42.00),
    Lancamento("Academia mensalidade", "saúde", -119.90),
]


def buscar(
    consulta: str,
    lancamentos: list[Lancamento],
    embedder: Embedder,
    top: int = 5,
) -> list[tuple[Lancamento, float]]:
    """Retorna os `top` lançamentos mais similares à consulta, com score."""
    vetores = embedder.embed([consulta] + [l.descricao for l in lancamentos])
    vetor_consulta, vetores_lancamentos = vetores[0], vetores[1:]
    ranqueados = sorted(
        zip(lancamentos, vetores_lancamentos),
        key=lambda par: similaridade_cosseno(vetor_consulta, par[1]),
        reverse=True,
    )
    return [
        (lancamento, similaridade_cosseno(vetor_consulta, vetor))
        for lancamento, vetor in ranqueados[:top]
    ]


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Busca semântica de lançamentos")
    parser.add_argument("consulta", help='o que procurar, ex.: "supermercado"')
    parser.add_argument("--top", type=int, default=5, help="quantos resultados mostrar")
    args = parser.parse_args(argv)

    embedder = embedder_padrao()
    print(f"Embedder: {type(embedder).__name__}\n")
    for lancamento, score in buscar(args.consulta, LANCAMENTOS_EXEMPLO, embedder, args.top):
        print(f"{score:.3f}  {lancamento.descricao:<35} {lancamento.categoria:<14} R$ {lancamento.valor:>9.2f}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

"""Testes do caminho principal. Rodam sem chave e sem dependências:

    cd python-ia/busca-semantica && python3 -m unittest discover -s tests -v
"""

import os
import sys
import unittest

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from busca import LANCAMENTOS_EXEMPLO, buscar
from embeddings import HashingEmbedder, normalizar, similaridade_cosseno


class TestNormalizar(unittest.TestCase):
    def test_remove_acento_e_pontuacao(self):
        self.assertEqual(normalizar("Pão de Açúcar!"), ["pao", "de", "acucar"])


class TestCosseno(unittest.TestCase):
    def test_vetores_identicos(self):
        self.assertAlmostEqual(similaridade_cosseno([1.0, 2.0], [1.0, 2.0]), 1.0)

    def test_vetor_zero_nao_quebra(self):
        self.assertEqual(similaridade_cosseno([0.0, 0.0], [1.0, 1.0]), 0.0)


class TestBuscaBaseline(unittest.TestCase):
    def setUp(self):
        self.embedder = HashingEmbedder()

    def test_acha_por_palavra_em_comum(self):
        resultados = buscar("uber", LANCAMENTOS_EXEMPLO, self.embedder, top=1)
        self.assertEqual(resultados[0][0].descricao, "Uber corrida centro")
        self.assertGreater(resultados[0][1], 0.0)

    def test_respeita_top_e_ordena_por_score(self):
        resultados = buscar("mensal", LANCAMENTOS_EXEMPLO, self.embedder, top=3)
        self.assertEqual(len(resultados), 3)
        scores = [score for _, score in resultados]
        self.assertEqual(scores, sorted(scores, reverse=True))

    def test_consulta_sem_match_tem_score_zero_no_topo(self):
        # Baseline não entende sinônimo: "comida" não casa com nada.
        # É exatamente a limitação que o GeminiEmbedder resolve.
        resultados = buscar("comida", LANCAMENTOS_EXEMPLO, self.embedder, top=1)
        self.assertEqual(resultados[0][1], 0.0)


if __name__ == "__main__":
    unittest.main()

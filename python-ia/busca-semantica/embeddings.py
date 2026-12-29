"""Embeddings de descrições de lançamentos financeiros.

Dois embedders atrás da mesma interface:
- HashingEmbedder: local, determinístico, sem chave nem dependência.
  É um baseline (bag-of-words com hashing) — roda em qualquer lugar e
  serve de referência mensurável para comparar com embeddings reais.
- GeminiEmbedder: chama a API de embeddings do Gemini via REST (urllib,
  sem SDK). Só é usado se GEMINI_API_KEY estiver no ambiente.

A decisão e os trade-offs estão em docs/adr/002-embedder-abstraido.md.
"""

from __future__ import annotations

import hashlib
import json
import math
import os
import re
import unicodedata
import urllib.request
from typing import Protocol


class Embedder(Protocol):
    def embed(self, textos: list[str]) -> list[list[float]]:
        """Retorna um vetor por texto, todos com a mesma dimensão."""
        ...


def normalizar(texto: str) -> list[str]:
    """Minúsculas, sem acento, só tokens alfanuméricos."""
    sem_acento = unicodedata.normalize("NFKD", texto.lower())
    sem_acento = "".join(c for c in sem_acento if not unicodedata.combining(c))
    return re.findall(r"[a-z0-9]+", sem_acento)


class HashingEmbedder:
    """Baseline local: cada token vira uma posição num vetor de dimensão fixa."""

    def __init__(self, dimensao: int = 256) -> None:
        self.dimensao = dimensao

    def embed(self, textos: list[str]) -> list[list[float]]:
        vetores = []
        for texto in textos:
            vetor = [0.0] * self.dimensao
            for token in normalizar(texto):
                indice = int(hashlib.md5(token.encode()).hexdigest(), 16) % self.dimensao
                vetor[indice] += 1.0
            vetores.append(vetor)
        return vetores


class GeminiEmbedder:
    """Embeddings reais via API do Gemini. Requer GEMINI_API_KEY no ambiente."""

    MODELO = "text-embedding-004"
    URL = "https://generativelanguage.googleapis.com/v1beta/models/{modelo}:embedContent"

    def __init__(self, api_key: str | None = None) -> None:
        self.api_key = api_key or os.environ.get("GEMINI_API_KEY")
        if not self.api_key:
            raise RuntimeError("GEMINI_API_KEY não definida; use o HashingEmbedder local.")

    def embed(self, textos: list[str]) -> list[list[float]]:
        vetores = []
        for texto in textos:
            corpo = json.dumps(
                {"model": f"models/{self.MODELO}", "content": {"parts": [{"text": texto}]}}
            ).encode()
            requisicao = urllib.request.Request(
                self.URL.format(model=self.MODELO),
                data=corpo,
                headers={"Content-Type": "application/json", "x-goog-api-key": self.api_key},
                method="POST",
            )
            with urllib.request.urlopen(requisicao, timeout=30) as resposta:
                dados = json.loads(resposta.read())
            vetores.append(dados["embedding"]["values"])
        return vetores


def embedder_padrao() -> Embedder:
    """Gemini se houver chave; baseline local caso contrário."""
    if os.environ.get("GEMINI_API_KEY"):
        return GeminiEmbedder()
    return HashingEmbedder()


def similaridade_cosseno(a: list[float], b: list[float]) -> float:
    produto = sum(x * y for x, y in zip(a, b))
    norma_a = math.sqrt(sum(x * x for x in a))
    norma_b = math.sqrt(sum(y * y for y in b))
    if norma_a == 0.0 or norma_b == 0.0:
        return 0.0
    return produto / (norma_a * norma_b)

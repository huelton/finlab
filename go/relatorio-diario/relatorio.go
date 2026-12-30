// Package main implementa o worker de relatório diário do finlab (Semana 2).
//
// O worker consome eventos de lançamento de uma fila (memória ou Redis),
// agrega por dia e categoria e imprime um relatório em Markdown. Valores
// trafegam em centavos (int64): dinheiro nunca é float.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Evento é um lançamento financeiro publicado na fila pela API (Java, na
// Semana 2) ou por qualquer produtor que respeite este contrato JSON.
type Evento struct {
	ID            string `json:"id"`
	Data          string `json:"data"` // AAAA-MM-DD
	Descricao     string `json:"descricao"`
	Categoria     string `json:"categoria"`
	ValorCentavos int64  `json:"valor_centavos"` // positivo = receita, negativo = despesa
}

// Resultado do processamento de uma mensagem da fila.
type Resultado int

const (
	Aceito Resultado = iota
	Duplicado
	Invalido
)

// Agregador acumula os eventos aceitos. Filas entregam "pelo menos uma vez"
// (at-least-once), então o mesmo evento pode chegar duas vezes: a
// idempotência é pelo ID do evento, não pela posição na fila.
type Agregador struct {
	vistos     map[string]bool
	porDia     map[string]map[string]int64 // dia -> categoria -> total em centavos
	quantidade map[string]int              // dia -> nº de lançamentos aceitos
	Duplicados int
	Invalidos  int
}

func NovoAgregador() *Agregador {
	return &Agregador{
		vistos:     make(map[string]bool),
		porDia:     make(map[string]map[string]int64),
		quantidade: make(map[string]int),
	}
}

// Processar valida e agrega uma mensagem. Mensagem inválida não derruba o
// worker: é contada (numa versão de produção iria para uma dead-letter queue).
func (a *Agregador) Processar(payload []byte) Resultado {
	var ev Evento
	if err := json.Unmarshal(payload, &ev); err != nil || !ev.valido() {
		a.Invalidos++
		return Invalido
	}
	if a.vistos[ev.ID] {
		a.Duplicados++
		return Duplicado
	}
	a.vistos[ev.ID] = true
	if a.porDia[ev.Data] == nil {
		a.porDia[ev.Data] = make(map[string]int64)
	}
	a.porDia[ev.Data][ev.Categoria] += ev.ValorCentavos
	a.quantidade[ev.Data]++
	return Aceito
}

func (ev Evento) valido() bool {
	if ev.ID == "" || ev.Categoria == "" || ev.ValorCentavos == 0 {
		return false
	}
	_, err := time.Parse("2006-01-02", ev.Data)
	return err == nil
}

// Relatorio renderiza o fechamento de um dia em Markdown, categorias em
// ordem alfabética para a saída ser determinística (diffável e testável).
func (a *Agregador) Relatorio(dia string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Relatório diário — %s\n\n", dia)
	categorias := a.porDia[dia]
	if len(categorias) == 0 {
		b.WriteString("Nenhum lançamento neste dia.\n")
		return b.String()
	}
	nomes := make([]string, 0, len(categorias))
	for nome := range categorias {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)

	var receitas, despesas int64
	b.WriteString("| Categoria | Total |\n|---|---|\n")
	for _, nome := range nomes {
		total := categorias[nome]
		fmt.Fprintf(&b, "| %s | %s |\n", nome, FormatarBRL(total))
		if total > 0 {
			receitas += total
		} else {
			despesas += total
		}
	}
	fmt.Fprintf(&b, "\n- Lançamentos: %d\n", a.quantidade[dia])
	fmt.Fprintf(&b, "- Receitas: %s\n", FormatarBRL(receitas))
	fmt.Fprintf(&b, "- Despesas: %s\n", FormatarBRL(despesas))
	fmt.Fprintf(&b, "- Saldo do dia: %s\n", FormatarBRL(receitas+despesas))
	if a.Duplicados > 0 || a.Invalidos > 0 {
		fmt.Fprintf(&b, "- Ignorados: %d duplicado(s), %d inválido(s)\n", a.Duplicados, a.Invalidos)
	}
	return b.String()
}

// FormatarBRL formata centavos como moeda brasileira: -123456 -> "-R$ 1.234,56".
func FormatarBRL(centavos int64) string {
	sinal := ""
	if centavos < 0 {
		sinal = "-"
		centavos = -centavos
	}
	reais := fmt.Sprintf("%d", centavos/100)
	// Separador de milhar com ponto, da direita para a esquerda.
	var partes []string
	for len(reais) > 3 {
		partes = append([]string{reais[len(reais)-3:]}, partes...)
		reais = reais[:len(reais)-3]
	}
	partes = append([]string{reais}, partes...)
	return fmt.Sprintf("%sR$ %s,%02d", sinal, strings.Join(partes, "."), centavos%100)
}

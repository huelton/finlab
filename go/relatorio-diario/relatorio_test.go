package main

import (
	"context"
	"strings"
	"testing"
)

func TestAgregaPorCategoriaEDia(t *testing.T) {
	a := NovoAgregador()
	a.Processar([]byte(`{"id":"1","data":"2026-12-30","descricao":"Salário","categoria":"receita","valor_centavos":850000}`))
	a.Processar([]byte(`{"id":"2","data":"2026-12-30","descricao":"Mercado","categoria":"mercado","valor_centavos":-42317}`))
	a.Processar([]byte(`{"id":"3","data":"2026-12-29","descricao":"Ontem","categoria":"mercado","valor_centavos":-1000}`))

	relatorio := a.Relatorio("2026-12-30")
	for _, esperado := range []string{"| mercado | -R$ 423,17 |", "| receita | R$ 8.500,00 |", "Saldo do dia: R$ 8.076,83"} {
		if !strings.Contains(relatorio, esperado) {
			t.Errorf("relatório sem %q:\n%s", esperado, relatorio)
		}
	}
}

func TestDuplicadoEIgnorado(t *testing.T) {
	a := NovoAgregador()
	payload := []byte(`{"id":"1","data":"2026-12-30","descricao":"Mercado","categoria":"mercado","valor_centavos":-1000}`)
	if r := a.Processar(payload); r != Aceito {
		t.Fatalf("primeira entrega: %v, esperado Aceito", r)
	}
	if r := a.Processar(payload); r != Duplicado {
		t.Fatalf("reentrega: %v, esperado Duplicado", r)
	}
	if relatorio := a.Relatorio("2026-12-30"); !strings.Contains(relatorio, "Saldo do dia: -R$ 10,00") {
		t.Errorf("duplicado contou duas vezes:\n%s", relatorio)
	}
}

func TestInvalidoNaoDerrubaWorker(t *testing.T) {
	a := NovoAgregador()
	for _, payload := range []string{
		`{quebrado`,
		`{"id":"","data":"2026-12-30","categoria":"mercado","valor_centavos":-100}`,
		`{"id":"2","data":"30/12/2026","categoria":"mercado","valor_centavos":-100}`,
		`{"id":"3","data":"2026-12-30","categoria":"mercado","valor_centavos":0}`,
	} {
		if r := a.Processar([]byte(payload)); r != Invalido {
			t.Errorf("%s: %v, esperado Invalido", payload, r)
		}
	}
	if a.Invalidos != 4 {
		t.Errorf("Invalidos = %d, esperado 4", a.Invalidos)
	}
}

func TestFormatarBRL(t *testing.T) {
	casos := map[int64]string{
		0:       "R$ 0,00",
		5:       "R$ 0,05",
		-3890:   "-R$ 38,90",
		850000:  "R$ 8.500,00",
		1234567: "R$ 12.345,67",
	}
	for centavos, esperado := range casos {
		if obtido := FormatarBRL(centavos); obtido != esperado {
			t.Errorf("FormatarBRL(%d) = %q, esperado %q", centavos, obtido, esperado)
		}
	}
}

func TestConsumirDrenaFilaMemoria(t *testing.T) {
	fila := &FilaMemoria{}
	for _, payload := range eventosDemo("2026-12-30") {
		fila.Push(payload)
	}
	a := NovoAgregador()
	lidas, err := Consumir(context.Background(), fila, a)
	if err != nil {
		t.Fatalf("Consumir: %v", err)
	}
	if lidas != 6 || a.Duplicados != 1 || a.Invalidos != 1 {
		t.Errorf("lidas=%d duplicados=%d inválidos=%d, esperado 6/1/1", lidas, a.Duplicados, a.Invalidos)
	}
}

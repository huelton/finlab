package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"
)

// eventosDemo são fictícios e incluem de propósito um duplicado e um
// payload inválido, para o relatório mostrar a idempotência funcionando.
func eventosDemo(dia string) [][]byte {
	eventos := []Evento{
		{ID: "demo-1", Data: dia, Descricao: "Salário", Categoria: "receita", ValorCentavos: 850000},
		{ID: "demo-2", Data: dia, Descricao: "Supermercado", Categoria: "mercado", ValorCentavos: -42317},
		{ID: "demo-3", Data: dia, Descricao: "Padaria", Categoria: "mercado", ValorCentavos: -3890},
		{ID: "demo-4", Data: dia, Descricao: "Conta de luz", Categoria: "moradia", ValorCentavos: -18742},
		{ID: "demo-2", Data: dia, Descricao: "Supermercado (reentrega)", Categoria: "mercado", ValorCentavos: -42317},
	}
	payloads := make([][]byte, 0, len(eventos)+1)
	for _, ev := range eventos {
		payload, _ := json.Marshal(ev)
		payloads = append(payloads, payload)
	}
	return append(payloads, []byte("{payload quebrado"))
}

func main() {
	modo := flag.String("modo", "demo", "demo (fila em memória) ou redis")
	endereco := flag.String("redis", envOu("REDIS_ADDR", "localhost:6379"), "endereço do Redis (host:porta)")
	nomeFila := flag.String("fila", "finlab:lancamentos", "chave da lista no Redis")
	dia := flag.String("dia", time.Now().Format("2006-01-02"), "dia do relatório (AAAA-MM-DD)")
	publicarDemo := flag.Bool("publicar-demo", false, "no modo redis, publica os eventos demo antes de consumir")
	flag.Parse()

	ctx := context.Background()
	agregador := NovoAgregador()

	var fila Fila
	switch *modo {
	case "demo":
		memoria := &FilaMemoria{}
		for _, payload := range eventosDemo(*dia) {
			memoria.Push(payload)
		}
		fila = memoria
	case "redis":
		redis := &FilaRedis{Endereco: *endereco, Nome: *nomeFila, Timeout: 5 * time.Second}
		if *publicarDemo {
			for _, payload := range eventosDemo(*dia) {
				if err := redis.Publicar(ctx, payload); err != nil {
					fmt.Fprintln(os.Stderr, "erro ao publicar demo:", err)
					os.Exit(1)
				}
			}
		}
		fila = redis
	default:
		fmt.Fprintf(os.Stderr, "modo desconhecido: %q (use demo ou redis)\n", *modo)
		os.Exit(2)
	}

	if _, err := Consumir(ctx, fila, agregador); err != nil {
		fmt.Fprintln(os.Stderr, "erro ao consumir a fila:", err)
		os.Exit(1)
	}
	fmt.Print(agregador.Relatorio(*dia))
}

func envOu(chave, padrao string) string {
	if valor := os.Getenv(chave); valor != "" {
		return valor
	}
	return padrao
}

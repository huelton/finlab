package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

// servidorFake responde cada comando recebido com a próxima resposta da
// lista, gravando os comandos para conferência. Sem Redis de verdade:
// o contrato testado é o protocolo RESP, não o servidor.
func servidorFake(t *testing.T, respostas ...string) (*FilaRedis, *[]string) {
	t.Helper()
	cliente, servidor := net.Pipe()
	comandos := &[]string{}
	go func() {
		defer servidor.Close()
		leitor := bufio.NewReader(servidor)
		for _, resposta := range respostas {
			// Lê o comando inteiro: linha *N seguida de N bulk strings.
			linha, err := leitor.ReadString('\n')
			if err != nil {
				return
			}
			var comando strings.Builder
			comando.WriteString(linha)
			n, _ := strconv.Atoi(strings.TrimSpace(linha[1:]))
			for i := 0; i < n; i++ {
				cabecalho, _ := leitor.ReadString('\n')
				comando.WriteString(cabecalho)
				tamanho, _ := strconv.Atoi(strings.TrimSpace(cabecalho[1:]))
				buf := make([]byte, tamanho+2)
				_, _ = io.ReadFull(leitor, buf)
				comando.Write(buf)
			}
			*comandos = append(*comandos, comando.String())
			_, _ = servidor.Write([]byte(resposta))
		}
	}()
	fila := &FilaRedis{Nome: "finlab:lancamentos", Timeout: time.Second, conn: cliente, leitor: bufio.NewReader(cliente)}
	return fila, comandos
}

func TestRedisPopDecodificaBLPOP(t *testing.T) {
	payload := `{"id":"1","data":"2026-12-30","categoria":"mercado","valor_centavos":-1000}`
	resposta := fmt.Sprintf("*2\r\n$18\r\nfinlab:lancamentos\r\n$%d\r\n%s\r\n", len(payload), payload)
	fila, comandos := servidorFake(t, resposta)

	obtido, tem, err := fila.Pop(context.Background())
	if err != nil || !tem {
		t.Fatalf("Pop: tem=%v err=%v", tem, err)
	}
	if string(obtido) != payload {
		t.Errorf("payload = %s, esperado %s", obtido, payload)
	}
	if len(*comandos) != 1 || !strings.Contains((*comandos)[0], "BLPOP") {
		t.Errorf("comando enviado = %q, esperado BLPOP", *comandos)
	}
}

func TestRedisPopTimeoutViraFilaVazia(t *testing.T) {
	fila, _ := servidorFake(t, "*-1\r\n")
	_, tem, err := fila.Pop(context.Background())
	if err != nil || tem {
		t.Errorf("Pop em timeout: tem=%v err=%v, esperado false/nil", tem, err)
	}
}

func TestRedisPublicarUsaRPUSH(t *testing.T) {
	fila, comandos := servidorFake(t, ":1\r\n")
	if err := fila.Publicar(context.Background(), []byte("{}")); err != nil {
		t.Fatalf("Publicar: %v", err)
	}
	if len(*comandos) != 1 || !strings.Contains((*comandos)[0], "RPUSH") {
		t.Errorf("comando enviado = %q, esperado RPUSH", *comandos)
	}
}

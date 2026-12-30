package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Fila é a porta de entrada do worker. Pop devolve (mensagem, true, nil)
// quando há item, (nil, false, nil) quando a fila está vazia/timeout —
// é o sinal de parada deste worker de fechamento diário (one-shot).
type Fila interface {
	Pop(ctx context.Context) ([]byte, bool, error)
}

// FilaMemoria é o adaptador local: zero dependência, roda e testa em
// qualquer máquina. É o padrão do modo demo, como o baseline do ADR 002.
type FilaMemoria struct {
	mu    sync.Mutex
	itens [][]byte
}

func (f *FilaMemoria) Push(payload []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.itens = append(f.itens, payload)
}

func (f *FilaMemoria) Pop(ctx context.Context) ([]byte, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.itens) == 0 {
		return nil, false, nil
	}
	item := f.itens[0]
	f.itens = f.itens[1:]
	return item, true, nil
}

// FilaRedis consome uma lista do Redis com BLPOP falando o protocolo RESP
// direto na stdlib (net + bufio), sem dependência externa — ver ADR 003.
// A conexão é preguiçosa e refeita se cair entre um Pop e outro.
type FilaRedis struct {
	Endereco string        // host:porta, ex.: localhost:6379
	Nome     string        // chave da lista, ex.: finlab:lancamentos
	Timeout  time.Duration // espera do BLPOP antes de declarar fila vazia

	conn   net.Conn
	leitor *bufio.Reader
}

func (f *FilaRedis) conectar(ctx context.Context) error {
	if f.conn != nil {
		return nil
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", f.Endereco)
	if err != nil {
		return fmt.Errorf("conectar no Redis %s: %w", f.Endereco, err)
	}
	f.conn = conn
	f.leitor = bufio.NewReader(conn)
	return nil
}

func (f *FilaRedis) fechar() {
	if f.conn != nil {
		f.conn.Close()
		f.conn = nil
		f.leitor = nil
	}
}

// comando envia um comando RESP e devolve a resposta já decodificada:
// string, int64, []any ou nil (array/bulk nulo).
func (f *FilaRedis) comando(ctx context.Context, args ...string) (any, error) {
	if err := f.conectar(ctx); err != nil {
		return nil, err
	}
	// Margem sobre o timeout do BLPOP para a leitura não expirar antes.
	_ = f.conn.SetDeadline(time.Now().Add(f.Timeout + 5*time.Second))
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(arg), arg)
	}
	if _, err := io.WriteString(f.conn, b.String()); err != nil {
		f.fechar()
		return nil, fmt.Errorf("enviar comando ao Redis: %w", err)
	}
	resposta, err := lerRESP(f.leitor)
	if err != nil {
		f.fechar()
		return nil, err
	}
	return resposta, nil
}

func (f *FilaRedis) Pop(ctx context.Context) ([]byte, bool, error) {
	segundos := int(f.Timeout.Seconds())
	if segundos < 1 {
		segundos = 1
	}
	resposta, err := f.comando(ctx, "BLPOP", f.Nome, strconv.Itoa(segundos))
	if err != nil {
		return nil, false, err
	}
	if resposta == nil { // timeout do BLPOP: fila vazia
		return nil, false, nil
	}
	partes, ok := resposta.([]any)
	if !ok || len(partes) != 2 {
		return nil, false, fmt.Errorf("resposta inesperada do BLPOP: %v", resposta)
	}
	payload, ok := partes[1].(string)
	if !ok {
		return nil, false, fmt.Errorf("payload inesperado do BLPOP: %v", partes[1])
	}
	return []byte(payload), true, nil
}

// Publicar empurra uma mensagem com RPUSH (produtor de demonstração/teste).
func (f *FilaRedis) Publicar(ctx context.Context, payload []byte) error {
	_, err := f.comando(ctx, "RPUSH", f.Nome, string(payload))
	return err
}

// lerRESP decodifica uma resposta RESP2: +simples, -erro, :inteiro,
// $bulk string e *array (ambos anuláveis com -1).
func lerRESP(r *bufio.Reader) (any, error) {
	linha, err := r.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("ler resposta do Redis: %w", err)
	}
	linha = strings.TrimSuffix(strings.TrimSuffix(linha, "\n"), "\r")
	if linha == "" {
		return nil, fmt.Errorf("resposta vazia do Redis")
	}
	prefixo, resto := linha[0], linha[1:]
	switch prefixo {
	case '+':
		return resto, nil
	case '-':
		return nil, fmt.Errorf("erro do Redis: %s", resto)
	case ':':
		return strconv.ParseInt(resto, 10, 64)
	case '$':
		tamanho, err := strconv.Atoi(resto)
		if err != nil || tamanho < 0 {
			return nil, err // bulk nulo ou tamanho inválido
		}
		buf := make([]byte, tamanho+2) // payload + CRLF
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, fmt.Errorf("ler bulk string do Redis: %w", err)
		}
		return string(buf[:tamanho]), nil
	case '*':
		quantidade, err := strconv.Atoi(resto)
		if err != nil || quantidade < 0 {
			return nil, err // array nulo (timeout do BLPOP)
		}
		itens := make([]any, 0, quantidade)
		for i := 0; i < quantidade; i++ {
			item, err := lerRESP(r)
			if err != nil {
				return nil, err
			}
			itens = append(itens, item)
		}
		return itens, nil
	default:
		return nil, fmt.Errorf("prefixo RESP desconhecido: %q", prefixo)
	}
}

// Consumir drena a fila até ela esvaziar (ou o contexto cancelar),
// agregando cada mensagem. Devolve quantas mensagens foram lidas.
func Consumir(ctx context.Context, fila Fila, agregador *Agregador) (int, error) {
	lidas := 0
	for {
		payload, tem, err := fila.Pop(ctx)
		if err != nil {
			return lidas, err
		}
		if !tem {
			return lidas, nil
		}
		agregador.Processar(payload)
		lidas++
	}
}

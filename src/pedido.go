package src

import (
	"fmt"
)

type Pedido struct {
	id         int
	prioridade int
	destino    string
}

type Lista struct {
	pedido Pedido
	prox   *Lista
}

func CriaPedido(i int, p int, d string) Pedido {
	ped := Pedido{id: i, prioridade: p, destino: d}
	return ped
}

func CriaLista() *Lista {
	node := &Lista{prox: nil}
	return node
}

func InsereEntrega(l *Lista, ped Pedido) {
	aux := l
	for aux.prox != nil {
		aux = aux.prox
	}
	aux.prox = &Lista{pedido: ped, prox: nil}
}

func CarregaCaminhao(f *Fila, p *Pilha) {
	if f.prox == nil {
		return
	}
	ped := Desenfileirar(f)
	Push(p, ped)
	CarregaCaminhao(f, p)
}

func RegistroHistorico(p *Pilha, l *Lista) {
	if p.prox == nil {
		return
	}
	ped := Pop(p)
	InsereEntrega(l, ped)
	RegistroHistorico(p, l)
}

func ImprimirRelatorio(l *Lista) {
	if l.prox == nil {
		return
	}
	ImprimirRelatorio(l.prox)
	aux := l.prox
	if aux == nil {
		return
	}
	fmt.Printf("ID:%d\n", aux.pedido.id)
	fmt.Printf("Prioridade:%d\n", aux.pedido.prioridade)
	fmt.Printf("Destino:%s\n", aux.pedido.destino)
}

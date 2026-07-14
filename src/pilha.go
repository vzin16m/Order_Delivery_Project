package src

import ()

type Pilha struct {
	pedido Pedido
	prox   *Pilha
}

func CriaPilha() *Pilha {
	node := &Pilha{prox: nil}
	return node
}

func Push(p *Pilha, ped Pedido) {
	aux := &Pilha{pedido: ped, prox: p.prox}
	p.prox = aux
}

func Pop(p *Pilha) Pedido {
	var ped Pedido
	if p.prox == nil {
		return ped
	}
	aux := p.prox
	ped = aux.pedido
	aux = aux.prox
	p.prox = aux
	return ped
}

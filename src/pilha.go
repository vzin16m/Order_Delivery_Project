package src

import ()

type Pilha struct {
	pedido Pedido
	prox   *Pilha
}

func CriaPilha() Pilha {
	var node Pilha
	return node
}

func Push(p *Pilha, ped Pedido) {
	if p == nil {
		p = &Pilha{pedido: ped, prox: nil}
		return
	}
	aux := &Pilha{pedido: ped, prox: p}
	p = aux
}

func Pop(p *Pilha) {
	if p == nil {
		return
	}
	aux := p
	aux = aux.prox
	p = aux
}

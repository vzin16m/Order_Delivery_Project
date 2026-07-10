package src

import ()

type Fila struct {
	pedido Pedido
	prox   *Fila
}

func CriarFila() Fila {
	var node Fila
	return node
}

func Enfileirar(f *Fila, p Pedido) {
	if f == nil {
		f = &Fila{pedido: p, prox: nil}
	}
	aux := f
	var novo *Fila

	if p.id == 1 {
		for aux.prox != nil {
			if aux.pedido.id == 1 {
				aux = aux.prox
				continue
			}
			break
		}
		novo = &Fila{pedido: p, prox: aux}
	}

	for aux.prox != nil {
		aux = aux.prox
	}
	novo = &Fila{pedido: p, prox: nil}
	aux.prox = novo
}

func Desenfileirar(f *Fila) Pedido {
	var p Pedido
	if f == nil {
		return p
	}
	aux := f
	p = aux.pedido
	aux = aux.prox
	f = aux
	return p
}

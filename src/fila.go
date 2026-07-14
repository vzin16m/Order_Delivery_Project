package src

import ()

type Fila struct {
	pedido Pedido
	prox   *Fila
}

func CriarFila() *Fila {
	node := &Fila{prox: nil}
	return node
}

func Enfileirar(f *Fila, ped Pedido) {
	if f.prox == nil {
		f.prox = &Fila{pedido: ped, prox: nil}
		return
	}
	aux := f
	var novo *Fila

	if ped.prioridade == 1 {
		for aux.prox != nil && aux.prox.pedido.prioridade == 1 {
			aux = aux.prox
		}
		novo = &Fila{pedido: ped, prox: aux.prox}
	} else {
		for aux.prox != nil {
			aux = aux.prox
		}
		novo = &Fila{pedido: ped, prox: nil}
	}
	aux.prox = novo
}

func Desenfileirar(f *Fila) Pedido {
	var ped Pedido
	if f.prox == nil {
		return ped
	}
	aux := f.prox
	ped = aux.pedido
	aux = aux.prox
	f.prox = aux
	return ped
}

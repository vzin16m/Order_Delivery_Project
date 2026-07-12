package src

import ()

type Pedido struct {
	id         int
	prioridade int
	destino    string
}

type Lista struct {
	pedido Pedido
	prox   *Lista
}

func CriaLista() Lista {
	var node Lista
	return node
}

func InsereEntrega(l *Lista, ped Pedido) {
	if l == nil {
		l = &Lista{pedido: ped, prox: nil}
	}

	aux := l
	for aux.prox != nil {
		aux = aux.prox
	}
	aux.prox = &Lista{pedido: ped, prox: nil}
}

func CarregaCaminhao(f *Fila, p *Pilha) {
	if f == nil {
		return
	}
	ped := Desenfileirar(f, ped)
	Push(p, ped)
	return CarregaCaminhao(f, p)
}

func RegistroHistorico(p *Pilha, l *Lista) {
	if p == nil {
		return
	}
	ped := Pop(p)

	return RegistroHistorico(p, l)
}

func ImprimirRelatorio(l *Lista) {
	return ImprimirRelatorio(l)
}

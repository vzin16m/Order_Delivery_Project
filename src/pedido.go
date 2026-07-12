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

func CarregaCaminhao(f *Fila, p *Pilha) {
	if f == nil {
		return
	}
	ped := Desenfileirar(f, ped)
	Push(p, ped)
	return CarregaCaminhao(f, p)
}

func RegistroHistorico(p *Pilha, l *Lista) {
	return RegistroHistorico(p, l)
}

func ImprimirRelatorio(l *Lista) {
	return ImprimirRelatorio(l)
}

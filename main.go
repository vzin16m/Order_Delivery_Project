package main

import (
	"fmt"
	fi "github.com/vzin16m/PedidoEntregaGo/src"
)

func main() {
	fmt.Printf("Iniciando\n")
	fila1 := fi.CriarFila()
	pilha1 := fi.CriaPilha()
	lista1 := fi.CriaLista()
	//p1 := fi.Pedido{Id: 100, Prioridade: 0, Destino: "São Paulo"}
	//p2 := fi.Pedido{Id: 101, Prioridade: 1, Destino: "Santos"}
	//p3 := fi.Pedido{Id: 102, Prioridade: 1, Destino: "Sergipe"}
	p1 := fi.CriaPedido(100, 0, "São Paulo")
	p2 := fi.CriaPedido(101, 1, "Santos")
	p3 := fi.CriaPedido(102, 1, "Sergipe")

	fi.Enfileirar(fila1, p1)
	fi.Enfileirar(fila1, p2)
	fi.Enfileirar(fila1, p3)

	fi.CarregaCaminhao(fila1, pilha1)

	fi.RegistroHistorico(pilha1, lista1)

	fi.ImprimirRelatorio(lista1)
}

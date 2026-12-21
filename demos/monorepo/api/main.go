// API de repasse: recebe o pedido e gera o lançamento do split.
package main

import (
	"fmt"

	"example.com/tramo/ledger"
)

func main() {
	valor := int64(5990)
	comissao := ledger.Comissao(valor)
	l, err := ledger.Novo("caixa", "vendedor-42", valor-comissao)
	if err != nil {
		panic(err)
	}
	fmt.Printf("api: lançamento %+v (comissão %d)\n", l, comissao)
}

